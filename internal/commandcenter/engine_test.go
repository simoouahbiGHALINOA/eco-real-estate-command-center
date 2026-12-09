package commandcenter

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDashboardSummarizesPortfolioLeaseAndMaintenanceData(t *testing.T) {
	dashboard, err := DefaultPortfolio().Dashboard()
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.PropertyCount != 3 || dashboard.UnitCount != 54 || dashboard.OccupiedUnits != 4 {
		t.Fatalf("unexpected portfolio totals: %+v", dashboard)
	}
	if dashboard.MonthlyScheduledRent != 7250 || dashboard.OpenWorkOrders != 2 || dashboard.CriticalWorkOrders != 1 {
		t.Fatalf("unexpected operating totals: %+v", dashboard)
	}
}

func TestValidateRejectsLeasesBeyondPropertyCapacity(t *testing.T) {
	portfolio := Portfolio{
		Properties: []Property{{ID: "p1", Name: "Maple", Units: 1}},
		Leases: []Lease{
			{ID: "l1", PropertyID: "p1", Tenant: "Tenant One", Status: "active"},
			{ID: "l2", PropertyID: "p1", Tenant: "Tenant Two", Status: "active"},
		},
	}
	if err := portfolio.Validate(); !errors.Is(err, ErrInvalidPortfolio) {
		t.Fatalf("Validate() error = %v, want invalid portfolio", err)
	}
}

func TestDashboardHandlerReturnsJSONAndRejectsOtherMethods(t *testing.T) {
	handler := NewHandler(DefaultPortfolio())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/dashboard", nil))
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("GET response = %d, %q", response.Code, response.Header().Get("Content-Type"))
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/dashboard", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want 405", response.Code)
	}
}
