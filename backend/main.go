package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/shopspring/decimal"
	"log"
	"net/http"
	"strings"
)

var clickHConnect = connect()

func connect() driver.Conn {
	var (
		ctx       = context.Background()
		conn, err = clickhouse.Open(&clickhouse.Options{
			Addr: []string{"reports-db:9000"},
			Auth: clickhouse.Auth{
				Database: "analytic",
				Username: "analytic_user",
				Password: "analytic_password",
			},
		})
	)

	if err != nil {
		log.Fatal(err)
	}

	if err := conn.Ping(ctx); err != nil {
		if exception, ok := err.(*clickhouse.Exception); ok {
			fmt.Printf("Exception [%d] %s \n%s\n", exception.Code, exception.Message, exception.StackTrace)
		}
		log.Fatal(err)
	}
	return conn
}

type Report struct {
	TemperatureCelsius decimal.Decimal `json:"temperature_celsius"`
	BatteryPercent     decimal.Decimal `json:"battery_percent"`
	ProsthesisName     string          `json:"prosthesis_name"`
	ProsthesisType     string          `json:"prosthesis_type"`
	ProsthesisId       uint64          `json:"prosthesis_id"`
	Username           string          `json:"username"`
}

func getReports(conn driver.Conn, username string) ([]Report, error) {
	ctx := context.Background()
	rows, err := conn.Query(ctx, `SELECT temperature_celsius, battery_percent, prosthesis_name, prosthesis_type, prosthesis_id, username from reports where username ILIKE ?`, username)
	if err != nil {
		log.Fatal(err)
	}

	var reports []Report
	for rows.Next() {
		var report Report
		if err := rows.Scan(&report.TemperatureCelsius, &report.BatteryPercent,
			&report.ProsthesisName, &report.ProsthesisType, &report.ProsthesisId, &report.Username); err != nil {
			log.Fatal(err)
		}
		reports = append(reports, report)
	}

	return reports, nil
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "*")
		w.Header().Add("Access-Control-Allow-Methods", "DELETE, POST, GET, OPTIONS")
		w.Header().Add("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		auth := r.Header.Get("Authorization")
		if auth == "" || !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		token, err := jwt.Parse(tokenStr, jwks.Keyfunc)
		if err != nil {
			http.Error(w, "invalid token parse", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}

		username := claims["given_name"]
		if username == nil || username == "" {
			http.Error(w, "invalid token empty username", http.StatusUnauthorized)
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), userNameKey, username))
		next.ServeHTTP(w, r)
	})
}

func handler(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value(userNameKey).(string)
	if !ok {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	reports, err := getReports(clickHConnect, username)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reports); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

var jwks keyfunc.Keyfunc

const userNameKey = "username"

func main() {
	realmURLRes := fmt.Sprintf("%s/realms/%s", "http://keycloak:8080", "reports-realm")
	jwksURL := fmt.Sprintf("%s/protocol/openid-connect/certs", realmURLRes)

	var err error
	jwks, err = keyfunc.NewDefault([]string{jwksURL})
	if err != nil {
		log.Fatalf("Failed to create JWK Set from resource at the given URL.\nError: %s", err)
	}

	http.Handle("/reports", Middleware(http.HandlerFunc(handler)))

	log.Fatal(http.ListenAndServe(":8000", nil))
}
