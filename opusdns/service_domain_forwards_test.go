package opusdns

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/opusdns/opusdns-go-client/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDomainForwardsService_UpdateDomainForwardConfig(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++

		switch requests {
		case 1:
			assert.Equal(t, "PUT", r.Method)
			assert.Equal(t, "/v1/domain-forwards/adaenemark.de/http", r.URL.Path)

			var req models.DomainForwardProtocolSetRequest
			err := json.NewDecoder(r.Body).Decode(&req)
			require.NoError(t, err)
			require.Len(t, req.Redirects, 1)
			assert.Equal(t, "/shop", req.Redirects[0].RequestPath)

			_ = json.NewEncoder(w).Encode(models.DomainForwardProtocolSet{
				Redirects: []models.HttpRedirect{
					{
						RequestProtocol: models.HttpProtocolHTTP,
						RequestHostname: "adaenemark.de",
						RequestPath:     "/shop",
						TargetProtocol:  models.HttpProtocolHTTPS,
						TargetHostname:  "www.adaenemark.de",
						TargetPath:      "/store",
						RedirectCode:    models.RedirectCodePermanent,
					},
				},
			})
		case 2:
			assert.Equal(t, "GET", r.Method)
			assert.Equal(t, "/v1/domain-forwards/adaenemark.de", r.URL.Path)

			_ = json.NewEncoder(w).Encode(models.DomainForward{
				Hostname: "adaenemark.de",
				Enabled:  true,
				HTTP: &models.DomainForwardProtocolSet{
					Redirects: []models.HttpRedirect{
						{
							RequestProtocol: models.HttpProtocolHTTP,
							RequestHostname: "adaenemark.de",
							RequestPath:     "/shop",
							TargetProtocol:  models.HttpProtocolHTTPS,
							TargetHostname:  "www.adaenemark.de",
							TargetPath:      "/store",
							RedirectCode:    models.RedirectCodePermanent,
						},
					},
				},
			})
		default:
			t.Fatalf("unexpected request %d: %s %s", requests, r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	forward, err := client.DomainForwards.UpdateDomainForwardConfig(
		context.Background(),
		"adaenemark.de",
		models.HttpProtocolHTTP,
		&models.DomainForwardProtocolSetRequest{
			Redirects: []models.HttpRedirectRequest{
				{
					RequestPath:    "/shop",
					TargetProtocol: models.HttpProtocolHTTPS,
					TargetHostname: "www.adaenemark.de",
					TargetPath:     "/store",
					RedirectCode:   models.RedirectCodePermanent,
				},
			},
		},
	)

	require.NoError(t, err)
	require.NotNil(t, forward)
	assert.Equal(t, "adaenemark.de", forward.Hostname)
	require.NotNil(t, forward.HTTP)
	require.Len(t, forward.HTTP.Redirects, 1)
	assert.Equal(t, "/store", forward.HTTP.Redirects[0].TargetPath)
	assert.Equal(t, 2, requests)
}

func TestDomainForwardsService_ListDomainForwardsByZone(t *testing.T) {
	t.Run("returns the real decode error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"zone_id": "zone_123", "zone_name": "example.com.", "domain_forwards": [{"hostname": "example.com.", "enabled": "yes"}]}`))
		}))
		defer server.Close()

		client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
		require.NoError(t, err)

		_, err = client.DomainForwards.ListDomainForwardsByZone(context.Background(), "example.com")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "of type bool")
		assert.NotContains(t, err.Error(), "[]models.DomainForward")
	})

	t.Run("falls back to bare list response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`[{"hostname": "example.com.", "enabled": true}]`))
		}))
		defer server.Close()

		client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
		require.NoError(t, err)

		forwards, err := client.DomainForwards.ListDomainForwardsByZone(context.Background(), "example.com")

		require.NoError(t, err)
		require.Len(t, forwards, 1)
		assert.Equal(t, "example.com.", forwards[0].Hostname)
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/dns/example.com/domain-forwards", r.URL.Path)

		_ = json.NewEncoder(w).Encode(models.DomainForwardZone{
			ZoneID:   "zone_123",
			ZoneName: "example.com.",
			DomainForwards: []models.DomainForward{
				{
					Hostname: "example.com.",
					Enabled:  true,
				},
				{
					Hostname: "www.example.com.",
					Enabled:  true,
				},
			},
		})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	// A trailing dot is trimmed, as for every other zone path.
	forwards, err := client.DomainForwards.ListDomainForwardsByZone(context.Background(), "example.com.")

	require.NoError(t, err)
	require.Len(t, forwards, 2)
	assert.Equal(t, "example.com.", forwards[0].Hostname)
	assert.Equal(t, "www.example.com.", forwards[1].Hostname)
}

func TestDomainForwardsService_GetDomainForwardSet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/domain-forwards/example.com/https", r.URL.Path)
		_ = json.NewEncoder(w).Encode(models.DomainForwardSetResponse{
			Hostname: "example.com",
			Protocol: models.HttpProtocolHTTPS,
		})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	set, err := client.DomainForwards.GetDomainForwardSet(context.Background(), "example.com", models.HttpProtocolHTTPS)
	require.NoError(t, err)
	assert.Equal(t, models.HttpProtocolHTTPS, set.Protocol)
}

func TestDomainForwardsService_CreateDomainForwardSet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/v1/domain-forwards/example.com", r.URL.Path)

		var req models.DomainForwardSetCreateRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		assert.Equal(t, models.HttpProtocolHTTPS, req.Protocol)
		require.Len(t, req.Redirects, 1)

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(models.DomainForwardSetResponse{Hostname: "example.com", Protocol: req.Protocol})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	set, err := client.DomainForwards.CreateDomainForwardSet(context.Background(), "example.com", &models.DomainForwardSetCreateRequest{
		Protocol: models.HttpProtocolHTTPS,
		Redirects: []models.HttpRedirectRequest{
			{RequestPath: "/", TargetProtocol: models.HttpProtocolHTTPS, TargetHostname: "dest.com", TargetPath: "/", RedirectCode: models.RedirectCodePermanent},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "example.com", set.Hostname)
}

func TestDomainForwardsService_PatchRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "PATCH", r.Method)
		assert.Equal(t, "/v1/domain-forwards", r.URL.Path)

		var req models.DomainForwardPatchOps
		_ = json.NewDecoder(r.Body).Decode(&req)
		require.Len(t, req.Ops, 1)
		assert.Equal(t, models.PatchOpRemove, req.Ops[0].Op)

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	err = client.DomainForwards.PatchRedirects(context.Background(), &models.DomainForwardPatchOps{
		Ops: []models.DomainForwardPatchOp{
			{Op: models.PatchOpRemove, Redirect: models.HttpRedirectRemove{RequestProtocol: models.HttpProtocolHTTPS, RequestHostname: "example.com", RequestPath: "/"}},
		},
	})
	require.NoError(t, err)
}

func TestDomainForwardsService_ListDomainForwards(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/domain-forwards", r.URL.Path)

		_ = json.NewEncoder(w).Encode(models.DomainForwardListResponse{
			Results: []models.DomainForward{
				{Hostname: "example.com", Enabled: true},
			},
			Pagination: models.Pagination{HasNextPage: false},
		})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	forwards, err := client.DomainForwards.ListDomainForwards(context.Background(), nil)
	require.NoError(t, err)
	require.Len(t, forwards, 1)
	assert.Equal(t, "example.com", forwards[0].Hostname)
}

func TestDomainForwardsService_ListDomainForwardsPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/domain-forwards", r.URL.Path)
		assert.Equal(t, "2", r.URL.Query().Get("page"))
		assert.Equal(t, "hostname", r.URL.Query().Get("sort_by"))
		// GET /v1/domain-forwards has no enabled filter; the deprecated option
		// must not be sent.
		assert.False(t, r.URL.Query().Has("enabled"))

		_ = json.NewEncoder(w).Encode(models.DomainForwardListResponse{
			Results: []models.DomainForward{
				{Hostname: "example.com", Enabled: true},
			},
			Pagination: models.Pagination{HasNextPage: false},
		})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	enabled := true
	resp, err := client.DomainForwards.ListDomainForwardsPage(context.Background(), &models.ListDomainForwardsOptions{
		Page:    2,
		SortBy:  models.DomainForwardSortByHostname,
		Enabled: &enabled, //nolint:staticcheck // checks that the deprecated filter is not sent
	})
	require.NoError(t, err)
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "example.com", resp.Results[0].Hostname)
}

func TestDomainForwardsService_GetDomainForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/domain-forwards/example.com", r.URL.Path)

		_ = json.NewEncoder(w).Encode(models.DomainForward{
			Hostname: "example.com",
			Enabled:  true,
		})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	forward, err := client.DomainForwards.GetDomainForward(context.Background(), "example.com")
	require.NoError(t, err)
	require.NotNil(t, forward)
	assert.Equal(t, "example.com", forward.Hostname)
	assert.True(t, forward.Enabled)
}

func TestDomainForwardsService_CreateDomainForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/v1/domain-forwards", r.URL.Path)

		var req models.DomainForwardCreateRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)
		assert.Equal(t, "example.com", req.Hostname)

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(models.DomainForward{
			Hostname: req.Hostname,
			Enabled:  true,
		})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	forward, err := client.DomainForwards.CreateDomainForward(context.Background(), &models.DomainForwardCreateRequest{
		Hostname: "example.com",
		Enabled:  true,
		HTTPS: &models.DomainForwardProtocolSetRequest{
			Redirects: []models.HttpRedirectRequest{
				{RequestPath: "/", TargetProtocol: models.HttpProtocolHTTPS, TargetHostname: "dest.com", TargetPath: "/", RedirectCode: models.RedirectCodePermanent},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, forward)
	assert.Equal(t, "example.com", forward.Hostname)
}

func TestDomainForwardsService_DeleteDomainForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Equal(t, "/v1/domain-forwards/example.com", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	err = client.DomainForwards.DeleteDomainForward(context.Background(), "example.com")
	require.NoError(t, err)
}

func TestDomainForwardsService_DeleteDomainForwardConfig(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Equal(t, "/v1/domain-forwards/example.com/https", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	err = client.DomainForwards.DeleteDomainForwardConfig(context.Background(), "example.com", models.HttpProtocolHTTPS)
	require.NoError(t, err)
}

func TestDomainForwardsService_EnableDomainForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "PATCH", r.Method)
		assert.Equal(t, "/v1/domain-forwards/example.com/enable", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	err = client.DomainForwards.EnableDomainForward(context.Background(), "example.com")
	require.NoError(t, err)
}

func TestDomainForwardsService_DisableDomainForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "PATCH", r.Method)
		assert.Equal(t, "/v1/domain-forwards/example.com/disable", r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	err = client.DomainForwards.DisableDomainForward(context.Background(), "example.com")
	require.NoError(t, err)
}

func TestDomainForwardsService_RemovedMetricsSendNoRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	ctx := context.Background()
	opts := &models.DomainForwardMetricsOptions{Hostname: "example.com"} //nolint:staticcheck // the deprecated stubs are under test
	forwards := client.DomainForwards

	calls := map[string]func() (interface{}, error){
		"GetMetrics":         func() (interface{}, error) { return forwards.GetMetrics(ctx, opts) },
		"GetTimeSeries":      func() (interface{}, error) { return forwards.GetTimeSeries(ctx, opts) },
		"GetGeoStats":        func() (interface{}, error) { return forwards.GetGeoStats(ctx, opts) },
		"GetBrowserStats":    func() (interface{}, error) { return forwards.GetBrowserStats(ctx, opts) },
		"GetPlatformStats":   func() (interface{}, error) { return forwards.GetPlatformStats(ctx, opts) },
		"GetReferrerStats":   func() (interface{}, error) { return forwards.GetReferrerStats(ctx, opts) },
		"GetStatusCodeStats": func() (interface{}, error) { return forwards.GetStatusCodeStats(ctx, opts) },
		"GetUserAgentStats":  func() (interface{}, error) { return forwards.GetUserAgentStats(ctx, opts) },
		"GetVisitsByKey": func() (interface{}, error) {
			return forwards.GetVisitsByKey(ctx, &models.DomainForwardVisitsByKeyOptions{Grouping: models.MetricsGroupingURL}) //nolint:staticcheck // the deprecated stubs are under test
		},
	}
	for name, call := range calls {
		result, err := call()
		assert.ErrorIs(t, err, ErrDomainForwardMetricsRemoved, name)
		assert.ErrorIs(t, err, ErrNotFound, name)
		assert.True(t, IsNotFoundError(err), name)
		assert.Nil(t, result, name)
	}

	assert.NotContains(t, ErrDomainForwardMetricsRemoved.Error(), "not found")
	assert.NotErrorIs(t, ErrNotFound, ErrDomainForwardMetricsRemoved)
}

func TestDomainForwardsService_ListZones(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/dns/domain-forwards", r.URL.Path)
		assert.Equal(t, "1", r.URL.Query().Get("page"))

		_ = json.NewEncoder(w).Encode(models.DomainForwardZoneListResponse{
			Results:    []models.DomainForwardZone{{ZoneName: "example.com"}},
			Pagination: models.Pagination{HasNextPage: false},
		})
	}))
	defer server.Close()

	client, err := NewClient(WithAPIKey("opk_test"), WithAPIEndpoint(server.URL))
	require.NoError(t, err)

	zones, err := client.DomainForwards.ListZones(context.Background(), nil)
	require.NoError(t, err)
	require.Len(t, zones, 1)
	assert.Equal(t, "example.com", zones[0].ZoneName)
}
