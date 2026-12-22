package api_test

import (
	"encoding/json"
	"fancylists/internal"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/go-cmp/cmp"
)

func TestCreateCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create test data
	list := CreateList(t, db, "List 1", TestUser1)

	body := fmt.Sprintf(`{"name": "Category 1", "list": %d}`, list.Id)
	req := httptest.NewRequest(http.MethodPost, "/api/categories/", GetPostBody(t, body))
	AddUser1AuthHeader(req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Got status %d, want %d, %v", rec.Code, http.StatusCreated, rec.Body)
	}

	var category *internal.Category
	if err := json.Unmarshal(rec.Body.Bytes(), &category); err != nil {
		t.Fatalf("Decode response: %v", err)
	}

	if category.Name != "Category 1" {
		t.Fatalf("Got name %s, want %s", category.Name, "Category 1")
	}

	if category.FancyList != list.Id {
		t.Fatalf("Got list %d, want %d", category.FancyList, list.Id)
	}

	if category.DisplayOrder != 10 {
		t.Fatalf("Got display order %d, want %d", category.DisplayOrder, 10)
	}
}

func TestUpdateCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test cases to run
	cases := []struct {
		name       string
		body       string
		updateBody string
	}{
		{
			name:       "Name only",
			body:       `{"name": "Category 2!"}`,
			updateBody: `{"name": "Category 2!"}`,
		},
		{
			name:       "Display order only",
			body:       `{"display_order": 0}`,
			updateBody: `{"display_order": 10}`,
		},
		{
			name:       "Name and display order",
			body:       `{"name": "Category 2!", "display_order": 0}`,
			updateBody: `{"name": "Category 2!", "display_order": 10}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Fresh DB and router for each test to isolate state
			db := NewTestDB(t)
			router := internal.GetRouter(db)

			// Create test data
			list := CreateList(t, db, "List 1", TestUser1)
			CreateCategory(t, db, "Category 1", list)
			category := CreateCategory(t, db, "Category 2", list)
			CreateCategory(t, db, "Category 3", list)

			// Update category according to test case
			req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/categories/%d/", category.Id), GetPostBody(t, tc.body))
			AddUser1AuthHeader(req)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			// Confirm status code
			if rec.Code != http.StatusOK {
				t.Fatalf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
			}

			// Create a copy of category, representing the data we expect back from the response
			data, _ := json.Marshal(category)
			var want *internal.Category
			json.Unmarshal(data, &want)

			// Update the copy with fields from test case
			json.Unmarshal([]byte(tc.updateBody), want)

			// Read the received data
			var got *internal.Category
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("Decode response: %v", err)
			}

			if diff := cmp.Diff(want, got); diff != "" {
				t.Fatalf("mismatch (-want +got):\n%s", diff)
			}

			// Retrieve parent list from scratch and check category has been updated
			req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list.Id), nil)
			AddUser1AuthHeader(req)
			rec = httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
			}

			// Check return value has been updated
			var gotList *internal.FancyList
			if err := json.Unmarshal(rec.Body.Bytes(), &gotList); err != nil {
				t.Fatalf("Decode response: %v", err)
			}

			categoryIndex := slices.IndexFunc(gotList.Categories, func(c *internal.Category) bool {
				return c.Id == category.Id
			})

			if categoryIndex == -1 {
				t.Fatalf("Updated category no longer appears in list")
			}

			got = gotList.Categories[categoryIndex]
			if diff := cmp.Diff(want, got); diff != "" {
				t.Fatalf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDeleteCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create test data
	list := CreateList(t, db, "List 1", TestUser1)
	category := CreateCategory(t, db, "Category 1", list)

	// Delete the category
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/categories/%d/", category.Id), nil)
	AddUser1AuthHeader(req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("Got status %d, want %d, %v", rec.Code, http.StatusNoContent, rec.Body)
	}

	// Retrieve parent list from scratch and check category has been deleted
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list.Id), nil)
	AddUser1AuthHeader(req)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
	}

	// Check return value has been updated
	var gotList *internal.FancyList
	if err := json.Unmarshal(rec.Body.Bytes(), &gotList); err != nil {
		t.Fatalf("Decode response: %v", err)
	}

	categoryIndex := slices.IndexFunc(gotList.Categories, func(c *internal.Category) bool {
		return c.Id == category.Id
	})

	if categoryIndex != -1 {
		t.Fatalf("Deleted category still appears in list")
	}
}

func TestInvalidCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create test data
	list := CreateList(t, db, "List 1", TestUser1)
	category := CreateCategory(t, db, "Category 1", list)

	// Run all tests across GET, PATCH, and DELETE endpoints
	endpoints := []struct {
		method string
		body   string
	}{
		{method: http.MethodPatch, body: `{}`},
		{method: http.MethodDelete},
	}

	// Test cases to run
	cases := []struct {
		name       string
		method     string
		itemID     string
		authUser   *internal.User
		wantStatus int
	}{
		{
			name:       "Invalid ID format",
			itemID:     invalidID,
			authUser:   TestUser1,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "ID does not exist",
			itemID:     strconv.Itoa(nonexistentID),
			authUser:   TestUser1,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "Owner does not match",
			itemID:     strconv.Itoa(category.Id),
			authUser:   TestUser2,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, ep := range endpoints {
		t.Run(ep.method, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					body := GetPostBody(t, ep.body)

					req := httptest.NewRequest(ep.method, fmt.Sprintf("/api/categories/%s/", tc.itemID), body)
					req.Header.Set("Authorization", fmt.Sprintf("Token %s", tc.authUser.Key))

					rec := httptest.NewRecorder()
					router.ServeHTTP(rec, req)

					if rec.Code != tc.wantStatus {
						t.Errorf("Got status %d, want %d, %v", rec.Code, tc.wantStatus, rec.Body)
					}
				})
			}
		})
	}
}
