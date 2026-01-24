# Image Upload API Documentation

This document describes how to use the image upload functionality with Cloudinary integration.

## Overview

The API provides endpoints to upload and delete images using Cloudinary as the cloud storage service.

## Configuration

### Environment Variables

Add the following environment variables to your `.env` file:

```bash
CLOUDINARY_CLOUD_NAME=your_cloud_name
CLOUDINARY_API_KEY=your_api_key
CLOUDINARY_API_SECRET=your_api_secret
```

You can obtain these credentials from your [Cloudinary Dashboard](https://cloudinary.com/console).

## Endpoints

### 1. Upload Image

Upload an image file to Cloudinary.

**Endpoint:** `POST /api/v1/images/upload`

**Content-Type:** `multipart/form-data`

**Request Parameters:**

| Parameter | Type   | Required | Description                                       |
|-----------|--------|----------|---------------------------------------------------|
| image     | file   | Yes      | The image file to upload (JPEG, PNG, GIF, WebP)  |
| folder    | string | No       | The folder path in Cloudinary (default: "uploads")|

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Image uploaded successfully",
  "data": {
    "public_id": "uploads/my_image_abc123",
    "url": "http://res.cloudinary.com/your-cloud/image/upload/v1234567890/uploads/my_image_abc123.jpg",
    "secure_url": "https://res.cloudinary.com/your-cloud/image/upload/v1234567890/uploads/my_image_abc123.jpg",
    "format": "jpg",
    "resource_type": "image",
    "width": 1920,
    "height": 1080,
    "bytes": 245678
  }
}
```

**Error Responses:**

- **400 Bad Request**: Invalid file type or missing image file
- **500 Internal Server Error**: Upload failed

**Example using cURL:**

```bash
curl -X POST http://localhost:8080/api/v1/images/upload \
  -F "image=@/path/to/your/image.jpg" \
  -F "folder=products"
```

**Example using JavaScript (fetch):**

```javascript
const formData = new FormData();
formData.append('image', fileInput.files[0]);
formData.append('folder', 'products');

const response = await fetch('http://localhost:8080/api/v1/images/upload', {
  method: 'POST',
  body: formData
});

const result = await response.json();
console.log(result.data.secure_url); // Use this URL to display the image
```

### 2. Delete Image

Delete an image from Cloudinary using its public ID.

**Endpoint:** `DELETE /api/v1/images`

**Content-Type:** `application/json`

**Request Body:**

```json
{
  "public_id": "uploads/my_image_abc123"
}
```

**Success Response (200 OK):**

```json
{
  "success": true,
  "message": "Image deleted successfully",
  "data": {
    "message": "Image deleted successfully"
  }
}
```

**Error Responses:**

- **400 Bad Request**: Missing or invalid public_id
- **500 Internal Server Error**: Deletion failed

**Example using cURL:**

```bash
curl -X DELETE http://localhost:8080/api/v1/images \
  -H "Content-Type: application/json" \
  -d '{"public_id": "uploads/my_image_abc123"}'
```

**Example using JavaScript (fetch):**

```javascript
const response = await fetch('http://localhost:8080/api/v1/images', {
  method: 'DELETE',
  headers: {
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    public_id: 'uploads/my_image_abc123'
  })
});

const result = await response.json();
console.log(result.data.message);
```

## Supported Image Formats

The following image formats are supported:

- JPEG/JPG
- PNG
- GIF
- WebP

Files with other content types will be rejected with a 400 Bad Request error.

## File Size Limits

The default file size limit is determined by your Gin configuration. To modify it, update the `MaxMultipartMemory` in your router setup.

Cloudinary also has upload limits based on your plan. Check your [Cloudinary plan limits](https://cloudinary.com/pricing) for details.

## Security Considerations

1. **API Credentials**: Never commit your Cloudinary credentials to version control. Always use environment variables.

2. **File Validation**: The API validates file types to ensure only images are uploaded. Additional validation can be added as needed.

3. **Access Control**: Consider adding authentication middleware to protect these endpoints in production.

4. **Rate Limiting**: Implement rate limiting to prevent abuse of the upload endpoint.

## Best Practices

1. **Store public_id**: Save the `public_id` returned from the upload in your database. You'll need it to delete the image later.

2. **Use secure_url**: Always use the `secure_url` (HTTPS) for displaying images in your application.

3. **Organize with folders**: Use the `folder` parameter to organize images by category, user, or purpose.

4. **Cleanup**: Implement a cleanup process to delete unused images from Cloudinary to manage storage costs.

## Error Handling

All endpoints return errors in the following format:

```json
{
  "success": false,
  "message": "Error description",
  "error": "Detailed error message"
}
```

Common error scenarios:

- **Missing Cloudinary Config**: If Cloudinary environment variables are not set, the upload will fail with a 500 error
- **Invalid File Type**: Non-image files will be rejected with a 400 error
- **Upload Failure**: Network issues or Cloudinary service problems will result in a 500 error
- **Delete Failure**: Attempting to delete a non-existent image may succeed or fail depending on Cloudinary's response

## Testing

### Using Postman

1. Create a new POST request to `http://localhost:8080/api/v1/images/upload`
2. Go to the "Body" tab
3. Select "form-data"
4. Add a key named "image" with type "File" and select an image file
5. Optionally add a key named "folder" with type "Text" and enter a folder name
6. Send the request

### Using Thunder Client (VS Code)

1. Create a new request
2. Set method to POST and URL to `http://localhost:8080/api/v1/images/upload`
3. Go to the Body tab
4. Select "Form"
5. Add "image" field with type "File" and select an image
6. Add "folder" field with type "Text" (optional)
7. Send the request
