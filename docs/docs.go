// Package docs contains generated Swagger documentation.
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "schemes": ["http"],
  "swagger": "2.0",
  "info": {
    "description": "API для создания, получения, оплаты и отмены заказов.",
    "title": "Order Service API",
    "termsOfService": "http://swagger.io/terms/",
    "contact": {
      "name": "API Support",
      "email": "support@example.com"
    },
    "license": {
      "name": "MIT",
      "url": "https://opensource.org/licenses/MIT"
    },
    "version": "1.0"
  },
  "host": "localhost:8080",
  "basePath": "/",
  "paths": {
    "/health": {
      "get": {
        "description": "Returns service health status.",
        "produces": ["application/json"],
        "tags": ["system"],
        "summary": "Health check",
        "responses": {
          "200": {
            "description": "OK",
            "schema": {"$ref": "#/definitions/transport.HealthResponse"}
          }
        }
      }
    },
    "/orders/": {
      "post": {
        "description": "Creates a new order with status \"new\".",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "tags": ["orders"],
        "summary": "Create order",
        "parameters": [
          {
            "description": "Order creation data",
            "name": "request",
            "in": "body",
            "required": true,
            "schema": {"$ref": "#/definitions/transport.CreateOrderRequest"}
          }
        ],
        "responses": {
          "201": {"description": "Created", "schema": {"$ref": "#/definitions/transport.OrderResponse"}},
          "400": {"description": "Invalid request body", "schema": {"$ref": "#/definitions/transport.ErrorResponse"}},
          "500": {"description": "Internal server error", "schema": {"$ref": "#/definitions/transport.ErrorResponse"}}
        }
      }
    },
    "/orders/{id}": {
      "get": {
        "description": "Returns order data by identifier.",
        "produces": ["application/json"],
        "tags": ["orders"],
        "summary": "Get order by ID",
        "parameters": [
          {"type": "integer", "description": "Order ID", "name": "id", "in": "path", "required": true}
        ],
        "responses": {
          "200": {"description": "OK", "schema": {"$ref": "#/definitions/transport.OrderResponse"}},
          "400": {"description": "Invalid order ID", "schema": {"$ref": "#/definitions/transport.ErrorResponse"}},
          "404": {"description": "Order not found", "schema": {"$ref": "#/definitions/transport.ErrorResponse"}}
        }
      }
    },
    "/orders/{id}/cancel": {
      "post": {
        "description": "Changes order status to \"cancelled\".",
        "produces": ["application/json"],
        "tags": ["orders"],
        "summary": "Cancel order",
        "parameters": [
          {"type": "integer", "description": "Order ID", "name": "id", "in": "path", "required": true}
        ],
        "responses": {
          "200": {"description": "OK", "schema": {"$ref": "#/definitions/transport.StatusResponse"}},
          "400": {"description": "Invalid order ID or business error", "schema": {"$ref": "#/definitions/transport.ErrorResponse"}}
        }
      }
    },
    "/orders/{id}/pay": {
      "post": {
        "description": "Changes order status to \"paid\".",
        "produces": ["application/json"],
        "tags": ["orders"],
        "summary": "Pay order",
        "parameters": [
          {"type": "integer", "description": "Order ID", "name": "id", "in": "path", "required": true}
        ],
        "responses": {
          "200": {"description": "OK", "schema": {"$ref": "#/definitions/transport.StatusResponse"}},
          "400": {"description": "Invalid order ID or business error", "schema": {"$ref": "#/definitions/transport.ErrorResponse"}}
        }
      }
    }
  },
  "definitions": {
    "transport.CreateOrderRequest": {
      "type": "object",
      "required": ["total_price"],
      "properties": {
        "total_price": {"description": "Total order amount. Must be greater than 0.", "type": "number", "example": 1499.9}
      }
    },
    "transport.ErrorResponse": {
      "type": "object",
      "properties": {"error": {"description": "Error message.", "type": "string", "example": "invalid order id"}}
    },
    "transport.HealthResponse": {
      "type": "object",
      "properties": {"status": {"description": "Service status.", "type": "string", "example": "ok"}}
    },
    "transport.OrderResponse": {
      "type": "object",
      "properties": {
        "created_at": {"description": "Order creation date and time.", "type": "string", "example": "2026-05-17T12:00:00Z"},
        "id": {"description": "Order identifier.", "type": "integer", "example": 1},
        "status": {"description": "Current order status.", "type": "string", "enum": ["new", "paid", "cancelled"], "example": "new"},
        "total_price": {"description": "Total order amount.", "type": "number", "example": 1499.9},
        "updated_at": {"description": "Order last update date and time.", "type": "string", "example": "2026-05-17T12:10:00Z"}
      }
    },
    "transport.StatusResponse": {
      "type": "object",
      "properties": {
        "order_id": {"description": "Order identifier.", "type": "integer", "example": 1},
        "status": {"description": "New order status.", "type": "string", "example": "paid"}
      }
    }
  }
}
`

// SwaggerInfo holds exported Swagger Info so clients can modify it.
var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "localhost:8080",
	BasePath:         "/",
	Schemes:          []string{"http"},
	Title:            "Order Service API",
	Description:      "API для создания, получения, оплаты и отмены заказов.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
	LeftDelim:        "{{",
	RightDelim:       "}}",
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
