# Validation Architecture

**Source:** `backend/internal/handler/`, `backend/internal/middleware/`

## Validation Strategy

HUNTIQ uses hand-written validation without a validation framework (`go-playground/validator` is not in `go.mod`). Each handler validates its own inputs.

## Validation Locations

### Request Body Parsing

Fiber's `c.BodyParser(&req)` parses JSON into a struct. It returns an error if the JSON is malformed:

```go
var req CreateProductRequest
if err := c.BodyParser(&req); err != nil {
    return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
}
```

### Field-Level Validation

After parsing, handlers validate individual fields:

```go
if req.Title == "" {
    return c.Status(400).JSON(fiber.Map{"error": "title is required"})
}
if req.Price < 0 {
    return c.Status(400).JSON(fiber.Map{"error": "price must be non-negative"})
}
if req.ListingType != "sale" && req.ListingType != "rent" {
    return c.Status(400).JSON(fiber.Map{"error": "listing type must be sale or rent"})
}
```

### Path Parameter Validation

Route path parameters are validated:

```go
productID, err := strconv.Atoi(c.Params("id"))
if err != nil || productID <= 0 {
    return c.Status(400).JSON(fiber.Map{"error": "invalid product ID"})
}
```

### Context User Validation

Authenticated handlers verify the user context:

```go
userID, ok := c.Locals("userID").(int)
if !ok {
    return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
}
```

## AI Input Validation

The AI service applies additional validation:

```go
// service.go
trimmed := strings.TrimSpace(req.Message)
if trimmed == "" {
    return nil, fmt.Errorf("question cannot be empty")
}
```

Then the Python classifier applies regex-based content validation.

## Config Validation (Startup)

The most aggressive validation occurs at startup in `config.go`:
- Secrets presence and length
- Base64 encoding validity for OTP key
- Required URL fields

These use `log.Fatal` to prevent running with insecure configuration.

## Database Constraint as Backstop

Even if application validation is bypassed (bug, test, direct API call), PostgreSQL's ENUM types, NOT NULL constraints, CHECK constraints, and UNIQUE constraints prevent invalid data from persisting.

This defense-in-depth approach means validation failures at the application layer are caught at the database layer as a last resort.
