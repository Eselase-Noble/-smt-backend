package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/vigil/backend/internal/collector"
	"github.com/vigil/backend/internal/models"
)

func main() {
	_ = godotenv.Load()

	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	serverURL := mustEnv("VIGIL_SERVER_URL")
	agentToken := mustEnv("VIGIL_AGENT_TOKEN")
	intervalSec := envInt("VIGIL_INTERVAL_SECONDS", 5)

	log.Info().
		Str("server", serverURL).
		Int("interval", intervalSec).
		Msg("vigil agent starting")

	ticker := time.NewTicker(time.Duration(intervalSec) * time.Second)
	defer ticker.Stop()

	client := &http.Client{Timeout: 10 * time.Second}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-quit:
			log.Info().Msg("agent shutting down")
			return

		case <-ticker.C:
			if err := sendMetrics(client, serverURL, agentToken); err != nil {
				log.Error().Err(err).Msg("send metrics failed")
			}
		}
	}
}

func sendMetrics(client *http.Client, serverURL, agentToken string) error {
	snap, err := collector.Collect()
	if err != nil {
		return fmt.Errorf("collect: %w", err)
	}

	payload := models.MetricIngestPayload{
		AgentToken: agentToken,
		Metric:     snap.Metric,
		Processes:  snap.Processes,
		Services:   snap.Services,
		AgentInfo:  snap.AgentInfo,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := client.Post(serverURL+"/api/v1/ingest", "application/json", bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	log.Debug().Float64("cpu", snap.Metric.CPUUsage).Msg("metrics sent")
	return nil
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatal().Str("key", key).Msg("required env var missing")
	}
	return v
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var n int
	fmt.Sscanf(v, "%d", &n)
	if n <= 0 {
		return fallback
	}
	return n
}
