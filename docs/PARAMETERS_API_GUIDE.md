# Parameters API Guide

The Parameters API provides a flexible key-value store for application configuration and common values. It allows you to store and retrieve configuration data with dynamic JSON structures.

## Overview

Parameters are used to store configuration settings that can be easily modified without code changes. Each parameter consists of a unique key and a flexible JSON value that can contain any structure.

## Entity Structure

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique identifier (UUID) |
| `key` | string | Unique key identifier for the parameter (1-100 chars) |
| `value` | object | JSON object containing the configuration data |
| `created_at` | datetime | Timestamp when the parameter was created |
| `updated_at` | datetime | Timestamp when the parameter was last updated |

## API Endpoints

### Create Parameter

Creates a new configuration parameter.

**Endpoint:** `POST /api/v1/parameters`

**Request Body:**
```json
{
    "key": "PARAMETER_KEY",
    "value": {
        "field1": "value1",
        "field2": 123
    }
}
```

**Response (201 Created):**
```json
{
    "success": true,
    "data": {
        "id": "5331b875-d1cb-4007-ad1e-b6866ecaf090",
        "key": "PARAMETER_KEY",
        "value": {
            "field1": "value1",
            "field2": 123
        },
        "created_at": "2026-01-25T18:52:27-05:00",
        "updated_at": "2026-01-25T18:52:27-05:00"
    },
    "message": "Parameter created successfully"
}
```

**Error Response (409 Conflict):**
```json
{
    "success": false,
    "error": "parameter with this key already exists",
    "message": "Parameter with this key already exists"
}
```

---

### List Parameters

Retrieves all parameters with optional filtering by key.

**Endpoint:** `GET /api/v1/parameters`

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `key` | string | Filter by key (partial match, case-insensitive) |
| `limit` | int | Number of results per page (default: 50, max: 100) |
| `offset` | int | Number of results to skip (default: 0) |

**Example Request:**
```
GET /api/v1/parameters?key=SCHEDULE&limit=10&offset=0
```

**Response (200 OK):**
```json
{
    "success": true,
    "data": [
        {
            "id": "d4d1678d-8a6d-4eb1-9913-f971a439be4f",
            "key": "SCHEDULE",
            "value": {
                "start_hour": "14:00:00",
                "end_hour": "23:00:00"
            },
            "created_at": "2026-01-25T23:52:15Z",
            "updated_at": "2026-01-25T23:52:15Z"
        }
    ],
    "meta": {
        "current_page": 1,
        "total_pages": 1,
        "total_items": 1,
        "page_size": 50
    }
}
```

---

### Get Parameter by Key

Retrieves a specific parameter by its exact key.

**Endpoint:** `GET /api/v1/parameters/:key`

**Example Request:**
```
GET /api/v1/parameters/SCHEDULE
```

**Response (200 OK):**
```json
{
    "success": true,
    "data": {
        "id": "d4d1678d-8a6d-4eb1-9913-f971a439be4f",
        "key": "SCHEDULE",
        "value": {
            "start_hour": "14:00:00",
            "end_hour": "23:00:00"
        },
        "created_at": "2026-01-25T23:52:15Z",
        "updated_at": "2026-01-25T23:52:15Z"
    }
}
```

**Error Response (404 Not Found):**
```json
{
    "success": false,
    "error": "parameter not found",
    "message": "Parameter not found"
}
```

---

## Use Cases

### 1. Store Business Hours / Schedule

```json
POST /api/v1/parameters
{
    "key": "SCHEDULE",
    "value": {
        "start_hour": "14:00:00",
        "end_hour": "23:00:00",
        "timezone": "America/Bogota",
        "days_open": ["monday", "tuesday", "wednesday", "thursday", "friday", "saturday"]
    }
}
```

### 2. Store Delivery Costs by Neighborhood

```json
POST /api/v1/parameters
{
    "key": "DELIVERY_COST",
    "value": {
        "data": [
            {
                "neighbourhood": "LA GRANJA",
                "price": 2000
            },
            {
                "neighbourhood": "LA GLORIA",
                "price": 3400
            },
            {
                "neighbourhood": "CENTRO",
                "price": 1500
            }
        ],
        "currency": "COP",
        "free_delivery_min": 50000
    }
}
```

### 3. Store Payment Methods Configuration

```json
POST /api/v1/parameters
{
    "key": "PAYMENT_METHODS",
    "value": {
        "enabled": ["cash", "card", "transfer"],
        "default": "cash",
        "card_surcharge_percent": 0,
        "transfer_accounts": [
            {
                "bank": "Bancolombia",
                "account_type": "savings",
                "account_number": "123456789"
            }
        ]
    }
}
```

### 4. Store Feature Flags

```json
POST /api/v1/parameters
{
    "key": "FEATURE_FLAGS",
    "value": {
        "enable_promotions": true,
        "enable_loyalty_points": false,
        "enable_scheduled_orders": true,
        "max_items_per_order": 50
    }
}
```

### 5. Store Contact Information

```json
POST /api/v1/parameters
{
    "key": "CONTACT_INFO",
    "value": {
        "phone": "+57 300 123 4567",
        "email": "contacto@ejemplo.com",
        "whatsapp": "+57 300 123 4567",
        "address": "Calle 123 #45-67, Ciudad",
        "social_media": {
            "instagram": "@ejemplo",
            "facebook": "ejemplo.oficial"
        }
    }
}
```

---

## Best Practices

### Key Naming Convention

- Use **UPPERCASE** with **underscores** for key names
- Be descriptive but concise
- Examples: `SCHEDULE`, `DELIVERY_COST`, `PAYMENT_METHODS`, `FEATURE_FLAGS`

### Value Structure

- Always use a consistent structure for each parameter type
- Include metadata when useful (e.g., `currency`, `timezone`)
- Use arrays for lists of items with the same structure
- Nest objects for related grouped data

### Validation Notes

- Keys must be unique across all parameters
- Keys must be between 1 and 100 characters
- Value must be a valid JSON object (not null, not primitive)

---

## Error Codes

| HTTP Code | Error | Description |
|-----------|-------|-------------|
| 400 | Validation failed | Invalid request body or missing required fields |
| 404 | Parameter not found | The requested parameter key does not exist |
| 409 | Duplicate key | A parameter with the same key already exists |
| 500 | Internal server error | Unexpected server error |
