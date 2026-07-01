package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAdminUsageAccountCostProfit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &adminUsageRepoCapture{
		costProfitSummaries: map[int64]usagestats.AccountCostProfitSummary{
			3: {
				AccountID:        3,
				Requests:         2,
				TotalTokens:      3000,
				TotalActualCost:  10,
				TotalAccountCost: 4,
				TotalProfit:      6,
				ProfitMargin:     0.6,
			},
		},
	}
	usageSvc := service.NewUsageService(repo, nil, nil, nil)
	adminSvc := newStubAdminService()
	handler := NewUsageHandler(usageSvc, nil, adminSvc, nil)
	router := gin.New()
	router.GET("/admin/usage/cost-profit/accounts", handler.AccountCostProfit)

	req := httptest.NewRequest(http.MethodGet, "/admin/usage/cost-profit/accounts?start_date=2026-06-01&end_date=2026-06-26&timezone=UTC&model=glm-5.2&group=2", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, []int64{3}, repo.costProfitAccountIDs)
	require.Equal(t, "glm-5.2", repo.costProfitFilters.Model)
	require.NotNil(t, repo.costProfitFilters.StartTime)
	require.NotNil(t, repo.costProfitFilters.EndTime)
	require.Equal(t, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), *repo.costProfitFilters.StartTime)
	require.Equal(t, time.Date(2026, 6, 27, 0, 0, 0, 0, time.UTC), *repo.costProfitFilters.EndTime)
	require.Equal(t, int64(2), adminSvc.lastListAccounts.groupID)

	var resp struct {
		Data AdminAccountCostProfitResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Equal(t, int64(1), resp.Data.Total)
	require.Len(t, resp.Data.Items, 1)
	require.Equal(t, int64(3), resp.Data.Items[0].Account.ID)
	require.Equal(t, 10.0, resp.Data.Items[0].Summary.TotalActualCost)
	require.Equal(t, 4.0, resp.Data.Items[0].Summary.TotalAccountCost)
	require.Equal(t, 6.0, resp.Data.Items[0].Summary.TotalProfit)
	require.Equal(t, 0.6, resp.Data.Items[0].Summary.ProfitMargin)
	require.Equal(t, 6.0, resp.Data.PageTotals.TotalProfit)
	require.Equal(t, 6.0, resp.Data.Totals.TotalProfit)
	require.Equal(t, 0.6, resp.Data.Totals.ProfitMargin)
}
