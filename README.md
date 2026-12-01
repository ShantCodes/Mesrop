# Mesrop

A tool to correct Armenian text into Iranian Armenian (Mesropian) orthography.

## Setup

### Backend
1. Ensure you have Go installed.
2. Navigate to  directory:
   `cd backend`
3. Install dependencies:
   `go mod tidy`
4. Run the server:
   `go run cmd/server/main.go`

### Frontend
1. Ensure you have Node.js and npm installed.
2. Navigate to  directory:
   `cd frontend`
3. Install dependencies:
   `npm install`
4. Run the development server:
   `npm run dev`

## Running
To run both concurrently, you'll need to open two terminals.
The backend server runs on `http://localhost:8080`.
The frontend dev server runs on `http://localhost:5173` (default for Vite).
