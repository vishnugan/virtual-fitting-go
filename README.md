# JPEG to 3D GLTF Converter

A modern web application built with Go 1.24 and Gin framework that converts uploaded JPEG images to 3D GLTF models.

## Features

- **Modern UI**: Clean, responsive, and visually appealing interface with drag-and-drop support
- **JPEG Validation**: Validates both file extension and MIME type (checks JPEG magic bytes)
- **Mock 3D Conversion**: Simulates JPEG-to-3D conversion by returning a sample GLTF cube model
- **File Management**: Automatically saves uploaded files to a temporary directory
- **Download Support**: Returns GLTF as a downloadable file with proper headers
- **Dark Mode Support**: Responsive design with automatic dark mode detection
- **Mobile Friendly**: Fully responsive layout for all screen sizes

## Project Structure

```
virtualfitting/
├── main.go                      # Gin server setup and routing
├── handlers/
│   ├── convert.go               # POST /convert endpoint handler
│   └── convert_test.go          # Handler tests
├── internal/
│   └── converter/
│       └── mock.go              # Mock GLTF generator
├── static/
│   ├── index.html               # Main UI page
│   ├── style.css                # Styling
│   └── script.js                # Client-side logic
├── testdata/
│   ├── sample.gltf              # Sample GLTF file
│   └── README.md                # Testdata documentation
├── main_test.go                 # Integration tests
├── Dockerfile                   # Multi-stage Docker build
├── go.mod                       # Go module definition
├── go.sum                       # Go dependencies checksums
└── README.md                    # This file
```

## Requirements

- Go 1.24 or later
- Docker (optional, for containerized deployment)

## Installation

1. Clone the repository or extract the project files
2. Navigate to the project directory:
   ```bash
   cd virtualfitting
   ```

3. Download dependencies (optional, `go run` will do this automatically):
   ```bash
   go mod download
   ```

## Running the Application Locally

### Using `go run`:

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### Building and running the binary:

```bash
go build -o virtualfitting .
./virtualfitting
```

### On Windows PowerShell:

```powershell
go run main.go
# Server starts on http://localhost:8080
```

## Running Tests

Run all tests with verbose output:

```bash
go test -v ./...
```

Run tests with coverage:

```bash
go test -v -cover ./...
```

Run tests for a specific package:

```bash
go test -v ./handlers
go test -v -run TestConvertValidJPEG ./
```

### Test Coverage

Tests include:

- ✅ `GET /` returns HTML with status 200
- ✅ `POST /convert` with valid JPEG returns GLTF file (200) with correct headers
- ✅ `POST /convert` with no file returns error (400)
- ✅ `POST /convert` with non-JPEG file returns error (400)
- ✅ `POST /convert` with invalid JPEG content returns error (400)
- ✅ `POST /convert` with .jpeg extension (not just .jpg)
- ✅ Uploaded files are saved to temp directory

## API Endpoints

### GET /

Returns the main HTML page with the JPEG upload interface.

**Response:** HTML page (200 OK)

### POST /convert

Accepts a multipart/form-data upload with a single field named `image`.

**Request:**
- Method: POST
- Content-Type: multipart/form-data
- Field name: `image`
- Accepted formats: .jpg, .jpeg

**Success Response (200 OK):**
```
Content-Type: model/gltf+json
Content-Disposition: attachment; filename="model.gltf"
Body: GLTF JSON data
```

**Error Response (400 Bad Request):**
```json
{
  "error": "Error message describing what went wrong"
}
```

Example error messages:
- "No image file provided"
- "Invalid file type. Only .jpg and .jpeg files are allowed."
- "File is not a valid JPEG image"

## Docker Usage

### Building the Docker image:

```bash
docker build -t virtualfitting:latest .
```

### Running the container:

```bash
docker run -p 8080:8080 virtualfitting:latest
```

The application will be available at `http://localhost:8080`

### Running in detached mode:

```bash
docker run -d -p 8080:8080 --name vf-converter virtualfitting:latest
```

### Viewing container logs:

```bash
docker logs vf-converter
```

### Stopping the container:

```bash
docker stop vf-converter
```

### Removing the container:

```bash
docker rm vf-converter
```

## UI Features

### Upload Section

1. **Drag-and-Drop Area**: Click or drag a JPEG file into the highlighted zone
2. **File Preview**: Displays a thumbnail of the selected image
3. **Choose JPEG Button**: Fallback file input button
4. **Convert Button**: Submits the form for conversion

### Status Display

1. **Loading Spinner**: Animated spinner while converting
2. **Success Message**: Confirmation when conversion completes
3. **Error Message**: Clear error description if something goes wrong
4. **Download Link**: Clickable button to download the GLTF model
5. **Auto-Download**: Browser automatically downloads the file

### Design

- **Soft Shadows**: Multiple shadow layers for depth
- **Rounded Corners**: Modern card-based UI design
- **Subtle Animations**: Smooth transitions and hover effects
- **Gradient Backgrounds**: Modern gradient color scheme (Indigo to Purple)
- **Light/Dark Mode**: Automatically adapts to system preference
- **Mobile Responsive**: Fully responsive on all screen sizes

## Configuration

### Upload Limits

The application has a 10MB file size limit for uploads. This can be modified in `main.go`:

```go
router.MaxMultipartMemory = 10 << 20 // Change the size here
```

### Port Configuration

The server listens on port 8080 by default. To change this, modify `main.go`:

```go
router.Run(":8080") // Change port number
```

### Temporary Directory

Uploaded files are saved to `./tmp/uploads`. To change this, modify `handlers/convert.go`:

```go
tmpDir := "./tmp/uploads" // Change path here
```

## Mock Converter Details

The application uses a mock 3D converter that returns a simple cube model in GLTF 2.0 format. In production, this can be replaced with:

- AI-based image-to-3D models (Shap-E, Point-E, etc.)
- 3D reconstruction algorithms
- External 3D generation APIs

The mock converter is located in `internal/converter/mock.go`.

## Security Considerations

1. **MIME Type Validation**: Validates JPEG magic bytes (FF D8 FF)
2. **Extension Validation**: Only accepts .jpg and .jpeg extensions
3. **Non-root User**: Docker container runs as non-root user (appuser)
4. **File Permissions**: Temporary files and directories have restricted permissions
5. **Input Sanitization**: Uses Go's built-in multipart package for safe file handling

## Troubleshooting

### Port 8080 already in use

Change the port in `main.go` or use a different port:

```bash
PORT=3000 go run main.go  # This won't work directly; modify main.go instead
```

Or modify `main.go` line with `router.Run(":3000")`

### Static files not found

Ensure the project is run from the `virtualfitting` directory:

```bash
cd virtualfitting
go run main.go
```

### Docker build fails

Ensure you have Docker installed and sufficient disk space:

```bash
docker --version
```

### Tests fail

Run tests with more verbose output:

```bash
go test -v -run TestName ./
```

Check that temporary directories exist:

```bash
mkdir -p tmp/uploads
```

## Development

### Adding new tests

Tests should follow the naming convention `*_test.go` and be placed in the same package as the code they test.

Example test structure:

```go
package handlers

import "testing"

func TestNewFeature(t *testing.T) {
    // Test implementation
}
```

### Modifying the UI

- Edit `static/index.html` for structure
- Edit `static/style.css` for styling
- Edit `static/script.js` for client-side logic

Changes take effect immediately after refreshing the browser (no rebuild needed).

### Adding new endpoints

1. Create handler function in `handlers/` package
2. Register route in `main.go` with `router.POST`, `router.GET`, etc.
3. Add tests in `handlers/*_test.go`
4. Update this README with new endpoint documentation

## License

This project is provided as-is for educational and development purposes.

## Support

For issues, questions, or improvements, please review the code comments and test files for detailed implementation information.
