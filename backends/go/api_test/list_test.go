package api_test

import (
	"encoding/json"
	"fancylists/internal"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

var nonexistentID = 999999999
var invalidID = "invalid"

func TestGetUserLists(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create two new lists
	_ = CreateList(t, db, "List 1", TestUser1)
	_ = CreateList(t, db, "List 2", TestUser1)

	req := httptest.NewRequest(http.MethodGet, "/api/lists", nil)
	AddUser1AuthHeader(req)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Got status %d, want %d, %v", w.Code, http.StatusOK, w.Body)
	}

	lists := []*internal.FancyList{}
	if err := json.Unmarshal(w.Body.Bytes(), &lists); err != nil {
		t.Fatalf("Decode response: %v", err)
	}

	if len(lists) != 2 {
		t.Fatalf("Got %d results, expected %d", len(lists), 2)
	}

	for i, list := range lists {
		expectedDisplayOrder := (i + 1) * 10
		if list.DisplayOrder != expectedDisplayOrder {
			t.Fatalf("Got display order %d, want %d", list.DisplayOrder, expectedDisplayOrder)
		}
	}
}

func TestGetList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	list1 := CreateList(t, db, "List 1", TestUser1)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list1.Id), nil)
	AddUser1AuthHeader(req)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Got status %d, want %d, %v", w.Code, http.StatusOK, w.Body)
	}

	var list *internal.FancyList
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("Decode response: %v", err)
	}

	if list.Name != "List 1" {
		t.Fatalf("Got name %s, want %s", list.Name, "List 1")
	}

	if list.Owner != TestUser1.Id {
		t.Fatalf("Got owner %d, want %d", list.Owner, TestUser1.Id)
	}

	if list.DisplayOrder != 10 {
		t.Fatalf("Got display order %d, want %d", list.DisplayOrder, 10)
	}
}

func TestCreateList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	body := `{"name": "List 1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/lists/", GetPostBody(t, body))
	AddUser1AuthHeader(req)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Got status %d, want %d, %v", w.Code, http.StatusCreated, w.Body)
	}

	var list *internal.FancyList
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatalf("Decode response: %v", err)
	}

	if list.Name != "List 1" {
		t.Fatalf("Got name %s, want %s", list.Name, "List 1")
	}

	if list.Owner != TestUser1.Id {
		t.Fatalf("Got owner %d, want %d", list.Owner, TestUser1.Id)
	}

	if list.DisplayOrder != 10 {
		t.Fatalf("Got display order %d, want %d", list.DisplayOrder, 10)
	}
}

func TestUpdateList(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test cases to run
	cases := []struct {
		name       string
		body       string
		updateBody string
	}{
		{
			name:       "Name only",
			body:       `{"name": "List 2!"}`,
			updateBody: `{"name": "List 2!"}`,
		},
		{
			name:       "Display order only",
			body:       `{"display_order": 0}`,
			updateBody: `{"display_order": 10}`,
		},
		{
			name:       "Name and display order",
			body:       `{"name": "List 2!", "display_order": 0}`,
			updateBody: `{"name": "List 2!", "display_order": 10}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Fresh DB and router for each test to isolate state
			db := NewTestDB(t)
			router := internal.GetRouter(db)

			// Create test lists
			CreateList(t, db, "List 1", TestUser1)
			list2 := CreateList(t, db, "List 2", TestUser1)
			CreateList(t, db, "List 3", TestUser1)

			// Update list 2 according to test case
			req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/lists/%d/", list2.Id), GetPostBody(t, tc.body))
			AddUser1AuthHeader(req)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			// Confirm status code
			if rec.Code != http.StatusOK {
				t.Fatalf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
			}

			// Create a copy of list2, representing the data we expect back from the response
			data, _ := json.Marshal(list2)
			var want *internal.FancyList
			json.Unmarshal(data, &want)

			// Update the copy with fields from test case
			json.Unmarshal([]byte(tc.updateBody), want)

			// Read the received data
			var got *internal.FancyList
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("Decode response: %v", err)
			}

			if diff := cmp.Diff(want, got, cmpopts.IgnoreUnexported(internal.FancyList{})); diff != "" {
				// if diff := cmp.Diff(want, got); diff != "" {
				t.Fatalf("mismatch (-want +got):\n%s", diff)
			}

			// Retrieve list from scratch and check return values
			req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list2.Id), nil)
			AddUser1AuthHeader(req)
			rec = httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("Got status %d, want %d, %v", rec.Code, http.StatusOK, rec.Body)
			}

			// Check return value has been updated
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("Decode response: %v", err)
			}

			if diff := cmp.Diff(want, got, cmpopts.IgnoreUnexported(internal.FancyList{})); diff != "" {
				t.Fatalf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDeleteList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create a list
	list := CreateList(t, db, "List 1", TestUser1)

	// Delete the list
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/lists/%d/", list.Id), nil)
	AddUser1AuthHeader(req)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("Got status %d, want %d, %v", w.Code, http.StatusNoContent, w.Body)
	}

	// Attempt to retrieve it again
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lists/%d/", list.Id), nil)
	AddUser1AuthHeader(req)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("Got status %d, want %d, %v", w.Code, http.StatusNotFound, w.Body)
	}
}

func TestInvalid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := NewTestDB(t)
	router := internal.GetRouter(db)

	// Create list that test cases can refer to
	list1 := CreateList(t, db, "List 1", TestUser1)

	// Run all tests across GET, PATCH, and DELETE endpoints
	endpoints := []struct {
		method string
		body   string
	}{
		{method: http.MethodGet},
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
			itemID:     strconv.Itoa(list1.Id),
			authUser:   TestUser2,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, ep := range endpoints {
		t.Run(ep.method, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					body := GetPostBody(t, ep.body)

					req := httptest.NewRequest(ep.method, fmt.Sprintf("/api/lists/%s/", tc.itemID), body)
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
