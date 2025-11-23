package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/pkg/errors"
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

func getReports(conn driver.Conn) ([]Report, error) {
	ctx := context.Background()
	rows, err := conn.Query(ctx, "SELECT temperature_celsius, battery_percent, prosthesis_name, prosthesis_type, prosthesis_id, username from reports")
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

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Allow-Methods", "DELETE, POST, GET, OPTIONS")
	w.Header().Add("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
	//w.WriteHeader(http.StatusOK)
	reports, err := getReports(clickHConnect)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reports); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	auth := r.Header.Get("Authorization")
	if auth == "" || !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		http.Error(w, "ddd", http.StatusInternalServerError)
		return
	}

	token := strings.TrimPrefix(auth, "Bearer ")
	fmt.Println(VerifyJWTAndRequireRole(token, ""))

	fmt.Println("Handling request for reports")
}

func main() {
	http.HandleFunc("/reports", handler)

	log.Fatal(http.ListenAndServe(":8000", nil))
}

func VerifyJWTAndRequireRole(tokenStr string, requiredRole string) (jwt.MapClaims, error) {
	realmURLRes := fmt.Sprintf("%s/realms/%s", "http://keycloak:8080", "reports-realm")
	jwksURL := fmt.Sprintf("%s/protocol/openid-connect/certs", realmURLRes)

	jwks, err := keyfunc.NewDefault([]string{jwksURL})
	if err != nil {
		log.Fatalf("Failed to create JWK Set from resource at the given URL.\nError: %s", err)
	}

	token, err := jwt.Parse(tokenStr, jwks.Keyfunc)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("Invalid token")
	}

	// Check roles in realm_access
	if realmAccess, ok := claims["realm_access"].(map[string]interface{}); ok {
		if roles, ok := realmAccess["roles"].([]interface{}); ok {
			for _, r := range roles {
				if r.(string) == requiredRole {
					return claims, nil
				}
			}
		}
	}

	return nil, nil
}
