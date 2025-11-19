# Property Service API Documentation

Base URL: `http://localhost:3001`

All protected endpoints require an `Authorization` header with a valid JWT token.

## Table of Contents
- [Health Check](#health-check)
- [Property Endpoints](#property-endpoints)
- [Unit Endpoints](#unit-endpoints)
- [Media & Document Endpoints](#media--document-endpoints)
- [Import Endpoints](#import-endpoints)

---

## Health Check

### GET /health
Check service health status.

**Request:**
```http
GET /health
```

**Response:**
```json
{
  "status": "ok",
  "service": "property-service",
  "version": "1.0.0"
}
```

---

## Property Endpoints

### 1. Create Property
**POST** `/api/properties`

**Authorization:** Required

**Request Body:**
```json
{
  "title": "Luxury Apartment Complex",
  "description": "Modern apartment complex with premium amenities",
  "property_type": "building",
  "category": "residential",
  "address": "123 Main Street",
  "city": "New York",
  "state": "NY",
  "country": "USA",
  "zip_code": "10001",
  "latitude": 40.7128,
  "longitude": -74.0060,
  "size_sqft": 50000,
  "size_sqm": 4645.15,
  "bedrooms": 100,
  "bathrooms": 120,
  "floors": 10,
  "year_built": 2020,
  "parking_spots": 50,
  "price": 15000000,
  "currency": "USD",
  "is_furnished": false,
  "has_elevator": true,
  "pet_friendly": true,
  "total_units": 50,
  "amenity_ids": [
    "550e8400-e29b-41d4-a716-446655440000"
  ]
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "owner_id": "987e6543-e21b-98d7-a654-426614174999",
    "title": "Luxury Apartment Complex",
    "description": "Modern apartment complex with premium amenities",
    "property_type": "building",
    "category": "residential",
    "status": "active",
    "address": "123 Main Street",
    "city": "New York",
    "state": "NY",
    "country": "USA",
    "zip_code": "10001",
    "latitude": 40.7128,
    "longitude": -74.0060,
    "size_sqft": 50000,
    "size_sqm": 4645.15,
    "bedrooms": 100,
    "bathrooms": 120,
    "floors": 10,
    "year_built": 2020,
    "parking_spots": 50,
    "price": 15000000,
    "currency": "USD",
    "price_per_sqft": 300,
    "is_furnished": false,
    "has_elevator": true,
    "pet_friendly": true,
    "total_units": 50,
    "view_count": 0,
    "favorite_count": 0,
    "created_at": "2025-11-19T10:30:00Z",
    "updated_at": "2025-11-19T10:30:00Z"
  },
  "message": "Property created successfully"
}
```

**Property Types:** `building`, `apartment`, `land`, `parking`, `commercial`  
**Categories:** `residential`, `commercial`, `industrial`, `land`

---

### 2. Get Property by ID
**GET** `/api/properties/:id`

**Request:**
```http
GET /api/properties/123e4567-e89b-12d3-a456-426614174000
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "owner_id": "987e6543-e21b-98d7-a654-426614174999",
    "title": "Luxury Apartment Complex",
    "description": "Modern apartment complex with premium amenities",
    "property_type": "building",
    "category": "residential",
    "status": "active",
    "address": "123 Main Street",
    "city": "New York",
    "state": "NY",
    "country": "USA",
    "price": 15000000,
    "currency": "USD",
    "size_sqft": 50000,
    "bedrooms": 100,
    "bathrooms": 120,
    "has_elevator": true,
    "pet_friendly": true,
    "units": [
      {
        "id": "unit-uuid-1",
        "unit_number": "A101",
        "floor": 1,
        "status": "available",
        "bedrooms": 2,
        "bathrooms": 2,
        "price": 350000
      }
    ],
    "media": [
      {
        "id": "media-uuid-1",
        "type": "image",
        "url": "https://example.com/image.jpg",
        "is_primary": true
      }
    ],
    "amenities": [
      {
        "amenity": {
          "id": "amenity-uuid-1",
          "name": "Swimming Pool",
          "icon": "pool"
        }
      }
    ],
    "created_at": "2025-11-19T10:30:00Z",
    "updated_at": "2025-11-19T10:30:00Z"
  }
}
```

---

### 3. Get My Properties
**GET** `/api/properties/my`

**Authorization:** Required

**Query Parameters:**
- `page` (optional, default: 1)
- `limit` (optional, default: 20, max: 100)

**Request:**
```http
GET /api/properties/my?page=1&limit=20
```

**Response:**
```json
{
  "success": true,
  "data": {
    "data": [
      {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "title": "Luxury Apartment Complex",
        "property_type": "building",
        "category": "residential",
        "status": "active",
        "address": "123 Main Street",
        "city": "New York",
        "price": 15000000,
        "currency": "USD",
        "media": [
          {
            "id": "media-uuid-1",
            "type": "image",
            "url": "https://example.com/image.jpg",
            "is_primary": true
          }
        ],
        "created_at": "2025-11-19T10:30:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "limit": 20,
    "total_pages": 1
  }
}
```

---

### 4. Update Property
**PUT** `/api/properties/:id`

**Authorization:** Required

**Request Body:** (all fields optional)
```json
{
  "title": "Updated Luxury Apartment Complex",
  "description": "Recently renovated apartment complex",
  "status": "active",
  "price": 16000000,
  "bedrooms": 105,
  "bathrooms": 125,
  "is_furnished": true,
  "has_elevator": true,
  "pet_friendly": false
}
```

**Status Values:** `active`, `under_maintenance`, `sold`, `vacant`, `occupied`, `inactive`

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "title": "Updated Luxury Apartment Complex",
    "description": "Recently renovated apartment complex",
    "status": "active",
    "price": 16000000,
    "updated_at": "2025-11-19T11:00:00Z"
  },
  "message": "Property updated successfully"
}
```

---

### 5. Delete Property
**DELETE** `/api/properties/:id`

**Authorization:** Required

**Query Parameters:**
- `hard` (optional, default: false) - Set to `true` for permanent deletion

**Request:**
```http
DELETE /api/properties/123e4567-e89b-12d3-a456-426614174000?hard=false
```

**Response:**
```json
{
  "success": true,
  "message": "Property deleted successfully"
}
```

---

### 6. Search Properties
**GET** `/api/properties/search`

**Query Parameters:** (all optional)
- `query` - Text search in title, description, address
- `property_type` - building, apartment, land, parking, commercial
- `category` - residential, commercial, industrial, land
- `status` - active, under_maintenance, sold, vacant, occupied, inactive
- `city` - City name
- `state` - State name
- `country` - Country name
- `min_price` - Minimum price
- `max_price` - Maximum price
- `min_size` - Minimum size in sqft
- `max_size` - Maximum size in sqft
- `min_bedrooms` - Minimum bedrooms
- `max_bedrooms` - Maximum bedrooms
- `min_bathrooms` - Minimum bathrooms
- `is_furnished` - true/false
- `has_elevator` - true/false
- `pet_friendly` - true/false
- `latitude` - For geolocation search
- `longitude` - For geolocation search
- `radius` - Search radius in km (requires lat/lng)
- `sort_by` - Field to sort by (price, size, created_at)
- `sort_order` - asc or desc
- `page` - Page number (default: 1)
- `limit` - Items per page (default: 20)

**Request:**
```http
GET /api/properties/search?city=New%20York&property_type=building&min_price=1000000&max_price=20000000&has_elevator=true&page=1&limit=20
```

**Response:**
```json
{
  "success": true,
  "data": {
    "data": [
      {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "title": "Luxury Apartment Complex",
        "property_type": "building",
        "category": "residential",
        "status": "active",
        "city": "New York",
        "price": 15000000,
        "size_sqft": 50000,
        "bedrooms": 100,
        "bathrooms": 120,
        "has_elevator": true,
        "media": [
          {
            "id": "media-uuid-1",
            "url": "https://example.com/image.jpg",
            "is_primary": true
          }
        ]
      }
    ],
    "total": 1,
    "page": 1,
    "limit": 20,
    "total_pages": 1
  }
}
```

---

### 7. Get Owner Statistics
**GET** `/api/properties/stats`

**Authorization:** Required

**Request:**
```http
GET /api/properties/stats
```

**Response:**
```json
{
  "success": true,
  "data": {
    "total_properties": 15,
    "active_count": 12,
    "sold_count": 3,
    "total_value": 45000000
  }
}
```

---

## Unit Endpoints

### 1. Create Unit
**POST** `/api/properties/:propertyId/units`

**Authorization:** Required

**Request Body:**
```json
{
  "unit_number": "A101",
  "floor": 1,
  "size_sqft": 1200,
  "size_sqm": 111.48,
  "bedrooms": 2,
  "bathrooms": 2,
  "price": 350000,
  "rent_price": 2500,
  "is_furnished": false,
  "has_balcony": true
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "unit-uuid-1",
    "property_id": "123e4567-e89b-12d3-a456-426614174000",
    "unit_number": "A101",
    "floor": 1,
    "status": "available",
    "size_sqft": 1200,
    "size_sqm": 111.48,
    "bedrooms": 2,
    "bathrooms": 2,
    "price": 350000,
    "rent_price": 2500,
    "currency": "USD",
    "is_furnished": false,
    "has_balcony": true,
    "created_at": "2025-11-19T10:30:00Z",
    "updated_at": "2025-11-19T10:30:00Z"
  },
  "message": "Unit created successfully"
}
```

---

### 2. Get Units by Property
**GET** `/api/properties/:propertyId/units`

**Request:**
```http
GET /api/properties/123e4567-e89b-12d3-a456-426614174000/units
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "unit-uuid-1",
      "property_id": "123e4567-e89b-12d3-a456-426614174000",
      "unit_number": "A101",
      "floor": 1,
      "status": "available",
      "bedrooms": 2,
      "bathrooms": 2,
      "price": 350000,
      "rent_price": 2500,
      "is_furnished": false,
      "has_balcony": true
    },
    {
      "id": "unit-uuid-2",
      "unit_number": "A102",
      "floor": 1,
      "status": "rented",
      "bedrooms": 2,
      "bathrooms": 2,
      "price": 350000,
      "tenant_id": "tenant-uuid-1",
      "lease_start": "2025-01-01T00:00:00Z",
      "lease_end": "2025-12-31T23:59:59Z"
    }
  ]
}
```

**Unit Status:** `available`, `rented`, `sold`, `reserved`

---

### 3. Update Unit
**PUT** `/api/properties/units/:id`

**Authorization:** Required

**Request Body:** (all fields optional)
```json
{
  "unit_number": "A101-Updated",
  "floor": 2,
  "status": "available",
  "size_sqft": 1250,
  "bedrooms": 3,
  "bathrooms": 2,
  "price": 375000,
  "rent_price": 2700,
  "is_furnished": true,
  "has_balcony": true
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "unit-uuid-1",
    "unit_number": "A101-Updated",
    "floor": 2,
    "status": "available",
    "price": 375000,
    "updated_at": "2025-11-19T11:00:00Z"
  },
  "message": "Unit updated successfully"
}
```

---

### 4. Delete Unit
**DELETE** `/api/properties/units/:id`

**Authorization:** Required

**Request:**
```http
DELETE /api/properties/units/unit-uuid-1
```

**Response:**
```json
{
  "success": true,
  "message": "Unit deleted successfully"
}
```

---

### 5. Assign Tenant to Unit
**POST** `/api/properties/units/:id/assign-tenant`

**Authorization:** Required

**Request Body:**
```json
{
  "tenant_id": "tenant-uuid-1",
  "lease_start": "2025-01-01T00:00:00Z",
  "lease_end": "2025-12-31T23:59:59Z"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "unit-uuid-1",
    "unit_number": "A101",
    "status": "rented",
    "tenant_id": "tenant-uuid-1",
    "lease_start": "2025-01-01T00:00:00Z",
    "lease_end": "2025-12-31T23:59:59Z",
    "updated_at": "2025-11-19T11:00:00Z"
  },
  "message": "Tenant assigned successfully"
}
```

---

## Media & Document Endpoints

### 1. Add Media to Property
**POST** `/api/properties/:id/media`

**Authorization:** Required

**Request Body:**
```json
{
  "type": "image",
  "url": "https://example.com/property-image.jpg",
  "thumbnail_url": "https://example.com/property-thumb.jpg",
  "title": "Front View",
  "description": "Beautiful front view of the property",
  "is_primary": true
}
```

**Media Types:** `image`, `video`, `360`

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "media-uuid-1",
    "property_id": "123e4567-e89b-12d3-a456-426614174000",
    "type": "image",
    "url": "https://example.com/property-image.jpg",
    "thumbnail_url": "https://example.com/property-thumb.jpg",
    "title": "Front View",
    "description": "Beautiful front view of the property",
    "is_primary": true,
    "created_at": "2025-11-19T10:30:00Z"
  },
  "message": "Media added successfully"
}
```

---

### 2. Delete Media
**DELETE** `/api/properties/:id/media/:mediaId`

**Authorization:** Required

**Request:**
```http
DELETE /api/properties/123e4567-e89b-12d3-a456-426614174000/media/media-uuid-1
```

**Response:**
```json
{
  "success": true,
  "message": "Media deleted successfully"
}
```

---

### 3. Add Document to Property
**POST** `/api/properties/:id/documents`

**Authorization:** Required

**Request Body:**
```json
{
  "type": "title_deed",
  "title": "Property Title Deed",
  "url": "https://example.com/documents/title-deed.pdf",
  "file_name": "title-deed.pdf"
}
```

**Document Types:** `title_deed`, `floor_plan`, `blueprint`, `certificate`, `contract`, `other`

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "doc-uuid-1",
    "property_id": "123e4567-e89b-12d3-a456-426614174000",
    "type": "title_deed",
    "title": "Property Title Deed",
    "url": "https://example.com/documents/title-deed.pdf",
    "file_name": "title-deed.pdf",
    "created_at": "2025-11-19T10:30:00Z"
  },
  "message": "Document added successfully"
}
```

---

## Import Endpoints

### 1. Import Properties from CSV
**POST** `/api/import/csv`

**Authorization:** Required

**Content-Type:** `multipart/form-data`

**Request:**
```http
POST /api/import/csv
Content-Type: multipart/form-data

file: [CSV file]
```

**CSV Format:**
```csv
title,description,property_type,category,address,city,state,country,price,size_sqft,bedrooms,bathrooms
Luxury Villa,Beautiful villa,building,residential,123 Main St,New York,NY,USA,2000000,5000,5,4
```

**Response:**
```json
{
  "success": true,
  "imported": 1,
  "errors": 0,
  "properties": [
    {
      "id": "property-uuid-1",
      "title": "Luxury Villa",
      "property_type": "building",
      "status": "active"
    }
  ],
  "error_list": []
}
```

---

### 2. Import Properties from JSON
**POST** `/api/import/json`

**Authorization:** Required

**Request Body:**
```json
{
  "properties": [
    {
      "title": "Luxury Villa",
      "description": "Beautiful villa with ocean view",
      "property_type": "building",
      "category": "residential",
      "address": "123 Main Street",
      "city": "Miami",
      "state": "FL",
      "country": "USA",
      "price": 2000000,
      "size_sqft": 5000,
      "bedrooms": 5,
      "bathrooms": 4,
      "has_elevator": true,
      "pet_friendly": true
    },
    {
      "title": "Downtown Office",
      "description": "Prime commercial space",
      "property_type": "commercial",
      "category": "commercial",
      "address": "456 Business Ave",
      "city": "New York",
      "state": "NY",
      "country": "USA",
      "price": 5000000,
      "size_sqft": 10000,
      "floors": 3
    }
  ]
}
```

**Response:**
```json
{
  "success": true,
  "imported": 2,
  "errors": 0,
  "properties": [
    {
      "id": "property-uuid-1",
      "title": "Luxury Villa",
      "status": "active"
    },
    {
      "id": "property-uuid-2",
      "title": "Downtown Office",
      "status": "active"
    }
  ],
  "error_list": []
}
```

---

## Error Responses

All endpoints may return error responses in the following format:

**400 Bad Request:**
```json
{
  "error": "Invalid request body"
}
```

**401 Unauthorized:**
```json
{
  "error": "Unauthorized: Missing user claims"
}
```

**404 Not Found:**
```json
{
  "error": "Property not found"
}
```

**500 Internal Server Error:**
```json
{
  "error": "Failed to create property"
}
```

---

## Frontend Integration Examples

### JavaScript/TypeScript (Axios)

```typescript
// Configure axios instance
import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:3001/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add auth token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Create property
const createProperty = async (propertyData) => {
  try {
    const response = await api.post('/properties', propertyData);
    return response.data;
  } catch (error) {
    console.error('Error creating property:', error.response?.data);
    throw error;
  }
};

// Search properties
const searchProperties = async (filters) => {
  try {
    const response = await api.get('/properties/search', { params: filters });
    return response.data;
  } catch (error) {
    console.error('Error searching properties:', error.response?.data);
    throw error;
  }
};

// Get property details
const getProperty = async (propertyId) => {
  try {
    const response = await api.get(`/properties/${propertyId}`);
    return response.data;
  } catch (error) {
    console.error('Error fetching property:', error.response?.data);
    throw error;
  }
};

// Update property
const updateProperty = async (propertyId, updates) => {
  try {
    const response = await api.put(`/properties/${propertyId}`, updates);
    return response.data;
  } catch (error) {
    console.error('Error updating property:', error.response?.data);
    throw error;
  }
};

// Upload CSV import
const importCSV = async (file) => {
  const formData = new FormData();
  formData.append('file', file);
  
  try {
    const response = await api.post('/import/csv', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
    return response.data;
  } catch (error) {
    console.error('Error importing CSV:', error.response?.data);
    throw error;
  }
};
```

### React Hook Example

```typescript
import { useState, useEffect } from 'react';
import api from './api';

const useProperties = (filters) => {
  const [properties, setProperties] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const fetchProperties = async () => {
      try {
        setLoading(true);
        const response = await api.get('/properties/search', { params: filters });
        setProperties(response.data.data.data);
      } catch (err) {
        setError(err);
      } finally {
        setLoading(false);
      }
    };

    fetchProperties();
  }, [filters]);

  return { properties, loading, error };
};
```

---

## Notes

1. All timestamps are in UTC ISO 8601 format
2. All monetary values are in the specified currency (default: USD)
3. UUIDs are used for all entity identifiers
4. Pagination starts at page 1
5. File uploads for media/documents should be handled separately (upload to storage service first, then submit URL)
6. Authentication is handled by the API Gateway which sets the `X-Auth-User-Claims` header
7. Soft delete is the default for properties; use `?hard=true` for permanent deletion
