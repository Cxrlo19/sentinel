package database

import (
	"context"
	"os"
	"testing"
	"time"
)

// This exercises the real retention query and foreign-key behavior, only on an
// explicitly supplied disposable integration database.
func TestRetentionPreservesIncidents(t *testing.T) {
	url := os.Getenv("SENTINEL_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set SENTINEL_TEST_DATABASE_URL to a disposable migrated database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var app, model string
	var telemetry, anomaly, alert int64
	if err = pool.QueryRow(ctx, "INSERT INTO applications(name) VALUES('Retention integration fixture') RETURNING id").Scan(&app); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, "INSERT INTO ml_models(application_id,version,artifact_path,training_sample_count) VALUES($1,1,'test',1) RETURNING id", app).Scan(&model); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `INSERT INTO telemetry(application_id,timestamp,response_time_ms,request_count,error_count,cpu_usage,memory_usage)
      VALUES($1,NOW()-INTERVAL '31 days',100,1,0,20,30) RETURNING id`, app).Scan(&telemetry); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, "INSERT INTO telemetry_predictions(telemetry_id,model_id,status,anomaly_score) VALUES($1,$2,'anomaly',-0.1)", telemetry, model); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, `INSERT INTO anomalies(telemetry_id,model_id,application_id,observed_at,anomaly_score)
      VALUES($1,$2,$3,NOW()-INTERVAL '31 days',-0.1) RETURNING id`, telemetry, model, app).Scan(&anomaly); err != nil {
		t.Fatal(err)
	}
	if err = pool.QueryRow(ctx, "INSERT INTO alerts(anomaly_id,application_id,severity,message,status) VALUES($1,$2,'high','Retention test','resolved') RETURNING id", anomaly, app).Scan(&alert); err != nil {
		t.Fatal(err)
	}
	if _, err = ExpireTelemetry(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var raw, pred, incident, savedAlert bool
	err = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM telemetry WHERE id=$1),
        EXISTS(SELECT 1 FROM telemetry_predictions WHERE telemetry_id=$1),
        EXISTS(SELECT 1 FROM anomalies WHERE id=$2 AND telemetry_id IS NULL),
        EXISTS(SELECT 1 FROM alerts WHERE id=$3)`, telemetry, anomaly, alert).Scan(&raw, &pred, &incident, &savedAlert)
	if err != nil {
		t.Fatal(err)
	}
	if raw || pred || !incident || !savedAlert {
		t.Fatalf("raw=%t prediction=%t anomaly preserved=%t alert preserved=%t", raw, pred, incident, savedAlert)
	}
}
