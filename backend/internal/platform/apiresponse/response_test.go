package apiresponse

import (
	"encoding/json"
	"testing"
)

type customer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestResponseJSON(t *testing.T) {
	response := Response[customer]{
		Data: customer{ID: "customer_123", Name: "John Smith"},
	}
	b, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"data":{"id":"customer_123","name":"John Smith"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestNew(t *testing.T) {
	b, err := json.Marshal(New(customer{ID: "customer_123", Name: "John Smith"}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"data":{"id":"customer_123","name":"John Smith"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestNewPaginated_NilSliceBecomesEmptyArray(t *testing.T) {
	var none []customer // nil
	b, err := json.Marshal(NewPaginated(none, 1, 20, 0))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"data":[],"meta":{"page":1,"limit":20,"total":0}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestNewPaginated(t *testing.T) {
	customers := []customer{
		{ID: "customer_123", Name: "John Smith"},
		{ID: "customer_456", Name: "Jane Doe"},
	}

	response := NewPaginated(customers, 1, 20, 2)

	if len(response.Data) != 2 {
		t.Errorf("Data length = %d, want 2", len(response.Data))
	}

	if response.Meta.Page != 1 {
		t.Errorf("Page = %d, want 1", response.Meta.Page)
	}

	if response.Meta.Limit != 20 {
		t.Errorf("Limit = %d, want 20", response.Meta.Limit)
	}

	if response.Meta.Total != 2 {
		t.Errorf("Total = %d, want 2", response.Meta.Total)
	}
}

func TestErrorResponse_WithDetails(t *testing.T) {
	resp := ErrorResponse{
		Error: APIError{
			Code:    "VALIDATION_ERROR",
			Message: "The request contains invalid fields.",
			Details: []ErrorDetail{
				{Field: "email", Message: "Must be a valid email address"},
			},
			RequestID: "abc_123",
		},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"error":{"code":"VALIDATION_ERROR","message":"The request contains invalid fields.","details":[{"field":"email","message":"Must be a valid email address"}],"request_id":"abc_123"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestErrorResponse_OmitsEmptyDetails(t *testing.T) {
	resp := ErrorResponse{
		Error: APIError{
			Code:      "NOT_FOUND",
			Message:   "The requested resource was not found.",
			RequestID: "abc-123",
		},
	}
	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"error":{"code":"NOT_FOUND","message":"The requested resource was not found.","request_id":"abc-123"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}
func TestNewError_WithoutDetails(t *testing.T) {
	resp := NewError("NOT_FOUND", "The requested resource was not found.", "abc-123")

	if resp.Error.Code != "NOT_FOUND" {
		t.Errorf("Code = %q, want %q", resp.Error.Code, "NOT_FOUND")
	}
	if resp.Error.Message != "The requested resource was not found." {
		t.Errorf("Message = %q, want %q", resp.Error.Message, "The requested resource was not found.")
	}
	if resp.Error.RequestID != "abc-123" {
		t.Errorf("RequestID = %q, want %q", resp.Error.RequestID, "abc-123")
	}
	if len(resp.Error.Details) != 0 {
		t.Errorf("Details length = %d, want 0", len(resp.Error.Details))
	}

	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"error":{"code":"NOT_FOUND","message":"The requested resource was not found.","request_id":"abc-123"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}

func TestNewError_WithMultipleDetails(t *testing.T) {
	resp := NewError(
		"VALIDATION_ERROR",
		"The request contains invalid fields.",
		"abc-123",
		ErrorDetail{Field: "email", Message: "Must be a valid email address."},
		ErrorDetail{Field: "name", Message: "Is required."},
	)

	if len(resp.Error.Details) != 2 {
		t.Fatalf("Details length = %d, want 2", len(resp.Error.Details))
	}
	if resp.Error.Details[0].Field != "email" {
		t.Errorf("Details[0].Field = %q, want %q", resp.Error.Details[0].Field, "email")
	}
	if resp.Error.Details[1].Field != "name" {
		t.Errorf("Details[1].Field = %q, want %q", resp.Error.Details[1].Field, "name")
	}

	b, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"error":{"code":"VALIDATION_ERROR","message":"The request contains invalid fields.","details":[{"field":"email","message":"Must be a valid email address."},{"field":"name","message":"Is required."}],"request_id":"abc-123"}}`
	if string(b) != want {
		t.Fatalf("got %s, want %s", b, want)
	}
}
