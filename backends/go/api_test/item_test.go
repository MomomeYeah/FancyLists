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

func TestCreateItem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create test data
	list := CreateList(t, db, "List 1", TestUser1)
	category := CreateCategory(t, db, "Category 1", list)

	body := fmt.Sprintf(`{"name": "Item 1", "category": %d}`, category.Id)
	req := httptest.NewRequest(http.MethodPost, "/api/items/", GetPostBody(t, body))
	AddUser1AuthHeader(req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Got status %d, want %d, %v", rec.Code, http.StatusCreated, rec.Body)
	}

	var item *internal.Item
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Errorf("Decode response: %v", err)
	}

	if item.Name != "Item 1" {
		t.Errorf("Got name %s, want %s", item.Name, "Item 1")
	}

	if item.Category != category.Id {
		t.Errorf("Got list %d, want %d", item.Category, category.Id)
	}

	if item.DisplayOrder != 10 {
		t.Errorf("Got display order %d, want %d", item.DisplayOrder, 10)
	}
}

func TestUpdateItem(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test cases to run
	cases := []struct {
		name       string
		body       string
		updateBody string
	}{
		{
			name:       "Name only",
			body:       `{"name": "Item 2!"}`,
			updateBody: `{"name": "Item 2!"}`,
		},
		{
			name:       "Display order only",
			body:       `{"display_order": 0}`,
			updateBody: `{"display_order": 10}`,
		},
		{
			name:       "Name and display order",
			body:       `{"name": "Item 2!", "display_order": 0}`,
			updateBody: `{"name": "Item 2!", "display_order": 10}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Fresh DB and router for each test to isolate state
			db := NewTestDB(t)
			router := internal.GetRouter(db)

			// Create test data
			list := CreateList(t, db, "List 1", TestUser1)
			category := CreateCategory(t, db, "Category 1", list)
			CreateItem(t, db, "Item 2", category)
			item := CreateItem(t, db, "Item 2", category)
			CreateItem(t, db, "Item 2", category)

			// Update item according to test case
			req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/items/%d/", item.Id), GetPostBody(t, tc.body))
			AddUser1AuthHeader(req)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			// Confirm status code
			if rec.Code != http.StatusOK {
				t.Errorf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
			}

			// Create a copy of item, representing the data we expect back from the response
			data, _ := json.Marshal(item)
			var want *internal.Item
			json.Unmarshal(data, &want)

			// Update the copy with fields from test case
			json.Unmarshal([]byte(tc.updateBody), want)

			// Read the received data
			var got *internal.Item
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Errorf("Decode response: %v", err)
			}

			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}

			// Retrieve parent list from scratch and check item has been updated
			req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list.Id), nil)
			AddUser1AuthHeader(req)
			rec = httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
			}

			// Check return value has been updated
			var gotList *internal.FancyList
			if err := json.Unmarshal(rec.Body.Bytes(), &gotList); err != nil {
				t.Errorf("Decode response: %v", err)
			}

			itemIndex := slices.IndexFunc(gotList.Items, func(i *internal.Item) bool {
				return i.Id == item.Id
			})

			if itemIndex == -1 {
				t.Errorf("Updated category no longer appears in list")
			}

			got = gotList.Items[itemIndex]
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestUpdateItemWithCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Fresh DB and router for each test to isolate state
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create test data
	list := CreateList(t, db, "List 1", TestUser1)
	category1 := CreateCategory(t, db, "Category 1", list)
	item1 := CreateItem(t, db, "Category 1 Item 1", category1)
	_ = CreateItem(t, db, "Category 1 Item 2", category1)
	category2 := CreateCategory(t, db, "Category 2", list)
	_ = CreateItem(t, db, "Category 2 Item 1", category2)
	_ = CreateItem(t, db, "Category 2 Item 2", category2)

	// Move item 1 to category 2
	body := fmt.Sprintf(`{"category": %d, "display_order": 1}`, category2.Id)
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/items/%d/", item1.Id), GetPostBody(t, body))
	AddUser1AuthHeader(req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// Confirm status code
	if rec.Code != http.StatusOK {
		t.Errorf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
	}

	// Create a copy of item 1, representing the data we expect back from the response
	data, _ := json.Marshal(item1)
	var want *internal.Item
	json.Unmarshal(data, &want)
	// Update the copy with expected fields
	expected := fmt.Sprintf(`{"category": %d, "display_order": 20}`, category2.Id)
	json.Unmarshal([]byte(expected), want)

	// Read the received data
	var got *internal.Item
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Errorf("Decode response: %v", err)
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}

	// Retrieve parent list from scratch and check item has been updated
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list.Id), nil)
	AddUser1AuthHeader(req)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
	}

	// Check return value has been updated
	var gotList *internal.FancyList
	if err := json.Unmarshal(rec.Body.Bytes(), &gotList); err != nil {
		t.Errorf("Decode response: %v", err)
	}

	itemIndex := slices.IndexFunc(gotList.Items, func(i *internal.Item) bool {
		return i.Id == item1.Id
	})

	if itemIndex == -1 {
		t.Errorf("Updated category no longer appears in list")
	}

	got = gotList.Items[itemIndex]
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestDeleteItem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create test data
	list := CreateList(t, db, "List 1", TestUser1)
	category := CreateCategory(t, db, "Category 1", list)
	item := CreateItem(t, db, "Item 1", category)

	// Delete the item
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/items/%d/", item.Id), nil)
	AddUser1AuthHeader(req)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("Got status %d, want %d, %v", rec.Code, http.StatusNoContent, rec.Body)
	}

	// Retrieve parent list from scratch and check category has been deleted
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list.Id), nil)
	AddUser1AuthHeader(req)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
	}

	// Check return value has been updated
	var gotList *internal.FancyList
	if err := json.Unmarshal(rec.Body.Bytes(), &gotList); err != nil {
		t.Errorf("Decode response: %v", err)
	}

	itemIndex := slices.IndexFunc(gotList.Items, func(i *internal.Item) bool {
		return i.Id == item.Id
	})

	if itemIndex != -1 {
		t.Errorf("Deleted item still appears in list")
	}
}

func TestInvalidItem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create test data
	list := CreateList(t, db, "List 1", TestUser1)
	category := CreateCategory(t, db, "Category 1", list)
	item := CreateItem(t, db, "Item 1", category)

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
			itemID:     strconv.Itoa(item.Id),
			authUser:   TestUser2,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, ep := range endpoints {
		t.Run(ep.method, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					body := GetPostBody(t, ep.body)

					req := httptest.NewRequest(ep.method, fmt.Sprintf("/api/items/%s/", tc.itemID), body)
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
