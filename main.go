package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// User represents a user entity
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

// In-memory storage for users
var users []User
var userIDCounter int

func main() {
	// Initialize with sample users
	users = []User{
		{ID: 1, Name: "John Doe", Email: "john@example.com", CreatedAt: time.Now()},
		{ID: 2, Name: "Jane Smith", Email: "jane@example.com", CreatedAt: time.Now()},
	}
	userIDCounter = 3

	// API routes
	http.HandleFunc("/api/health", healthHandler)
	http.HandleFunc("/api/users", usersHandler)
	http.HandleFunc("/api/users/create", createUserHandler)

	// Root route - serves the UI
	http.HandleFunc("/", rootHandler)

	// Start server
	port := ":9000"
	fmt.Printf("Server starting on port %s\n", port)
	fmt.Println("Access the application at http://localhost:9000")
	log.Fatal(http.ListenAndServe(port, nil))
}

// healthHandler handles GET /api/health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Message:   "API is running smoothly",
	}
	json.NewEncoder(w).Encode(response)
}

// usersHandler handles GET /api/users
func usersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// createUserHandler handles POST /api/users/create
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newUser struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if newUser.Name == "" || newUser.Email == "" {
		http.Error(w, "Name and email are required", http.StatusBadRequest)
		return
	}

	userIDCounter++
	user := User{
		ID:        userIDCounter,
		Name:      newUser.Name,
		Email:     newUser.Email,
		CreatedAt: time.Now(),
	}

	users = append(users, user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// rootHandler serves the HTML UI
func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, getHTML())
}

func getHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go REST API Tester</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
            color: #333;
        }
        
        .container {
            max-width: 1200px;
            margin: 0 auto;
        }
        
        header {
            text-align: center;
            color: white;
            margin-bottom: 40px;
        }
        
        h1 {
            font-size: 2.5rem;
            margin-bottom: 10px;
            text-shadow: 2px 2px 4px rgba(0,0,0,0.2);
        }
        
        .subtitle {
            font-size: 1.1rem;
            opacity: 0.9;
        }
        
        .endpoints {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .endpoint-card {
            background: white;
            border-radius: 12px;
            padding: 25px;
            box-shadow: 0 10px 30px rgba(0,0,0,0.2);
            transition: transform 0.3s ease, box-shadow 0.3s ease;
        }
        
        .endpoint-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 15px 40px rgba(0,0,0,0.3);
        }
        
        .endpoint-header {
            display: flex;
            align-items: center;
            margin-bottom: 15px;
            gap: 10px;
        }
        
        .method {
            padding: 5px 12px;
            border-radius: 5px;
            font-weight: bold;
            font-size: 0.85rem;
            text-transform: uppercase;
        }
        
        .method.get {
            background: #4CAF50;
            color: white;
        }
        
        .method.post {
            background: #2196F3;
            color: white;
        }
        
        .endpoint-path {
            font-family: 'Courier New', monospace;
            font-size: 1rem;
            color: #555;
        }
        
        .endpoint-description {
            color: #666;
            margin-bottom: 15px;
            font-size: 0.95rem;
            line-height: 1.5;
        }
        
        .input-group {
            margin-bottom: 15px;
        }
        
        .input-group label {
            display: block;
            margin-bottom: 5px;
            font-weight: 600;
            color: #333;
            font-size: 0.9rem;
        }
        
        .input-group input {
            width: 100%;
            padding: 10px;
            border: 2px solid #e0e0e0;
            border-radius: 6px;
            font-size: 0.95rem;
            transition: border-color 0.3s ease;
        }
        
        .input-group input:focus {
            outline: none;
            border-color: #667eea;
        }
        
        button {
            width: 100%;
            padding: 12px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            border-radius: 6px;
            font-size: 1rem;
            font-weight: 600;
            cursor: pointer;
            transition: opacity 0.3s ease, transform 0.2s ease;
        }
        
        button:hover {
            opacity: 0.9;
            transform: scale(1.02);
        }
        
        button:active {
            transform: scale(0.98);
        }
        
        button:disabled {
            opacity: 0.6;
            cursor: not-allowed;
        }
        
        .response {
            margin-top: 15px;
            padding: 15px;
            background: #f5f5f5;
            border-radius: 6px;
            border-left: 4px solid #667eea;
            max-height: 300px;
            overflow-y: auto;
        }
        
        .response pre {
            margin: 0;
            font-size: 0.85rem;
            white-space: pre-wrap;
            word-wrap: break-word;
        }
        
        .response.success {
            border-left-color: #4CAF50;
        }
        
        .response.error {
            border-left-color: #f44336;
        }
        
        .loading {
            display: inline-block;
            width: 16px;
            height: 16px;
            border: 3px solid rgba(255,255,255,.3);
            border-radius: 50%;
            border-top-color: white;
            animation: spin 1s ease-in-out infinite;
            margin-right: 8px;
        }
        
        @keyframes spin {
            to { transform: rotate(360deg); }
        }
        
        @media (max-width: 768px) {
            h1 {
                font-size: 2rem;
            }
            
            .endpoints {
                grid-template-columns: 1fr;
            }
            
            .endpoint-card {
                padding: 20px;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>🚀 Go REST API Tester</h1>
            <p class="subtitle">Test your API endpoints directly from the browser</p>
        </header>
        
        <div class="endpoints">
            <!-- Health Check Endpoint -->
            <div class="endpoint-card">
                <div class="endpoint-header">
                    <span class="method get">GET</span>
                    <span class="endpoint-path">/api/health</span>
                </div>
                <p class="endpoint-description">
                    Check the health status of the API. Returns the current status and timestamp.
                </p>
                <button onclick="testEndpoint('health')">Test Endpoint</button>
                <div id="response-health" class="response" style="display:none;"></div>
            </div>
            
            <!-- Get Users Endpoint -->
            <div class="endpoint-card">
                <div class="endpoint-header">
                    <span class="method get">GET</span>
                    <span class="endpoint-path">/api/users</span>
                </div>
                <p class="endpoint-description">
                    Retrieve all users from the system. Returns a list of all registered users.
                </p>
                <button onclick="testEndpoint('users')">Test Endpoint</button>
                <div id="response-users" class="response" style="display:none;"></div>
            </div>
            
            <!-- Create User Endpoint -->
            <div class="endpoint-card">
                <div class="endpoint-header">
                    <span class="method post">POST</span>
                    <span class="endpoint-path">/api/users/create</span>
                </div>
                <p class="endpoint-description">
                    Create a new user. Provide name and email to add a user to the system.
                </p>
                <div class="input-group">
                    <label for="user-name">Name:</label>
                    <input type="text" id="user-name" placeholder="Enter user name" value="Alice Johnson">
                </div>
                <div class="input-group">
                    <label for="user-email">Email:</label>
                    <input type="email" id="user-email" placeholder="Enter email address" value="alice@example.com">
                </div>
                <button onclick="testEndpoint('create-user')">Create User</button>
                <div id="response-create-user" class="response" style="display:none;"></div>
            </div>
        </div>
    </div>
    
    <script>
        async function testEndpoint(type) {
            const responseDiv = document.getElementById('response-' + type);
            const button = event.target;
            const originalText = button.textContent;
            
            // Show loading state
            button.disabled = true;
            button.innerHTML = '<span class="loading"></span>Loading...';
            responseDiv.style.display = 'block';
            responseDiv.className = 'response';
            responseDiv.innerHTML = '<pre>Requesting...</pre>';
            
            try {
                let response, data;
                
                if (type === 'health') {
                    response = await fetch('/api/health');
                    data = await response.json();
                } else if (type === 'users') {
                    response = await fetch('/api/users');
                    data = await response.json();
                } else if (type === 'create-user') {
                    const name = document.getElementById('user-name').value;
                    const email = document.getElementById('user-email').value;
                    
                    if (!name || !email) {
                        throw new Error('Name and email are required');
                    }
                    
                    response = await fetch('/api/users/create', {
                        method: 'POST',
                        headers: {
                            'Content-Type': 'application/json',
                        },
                        body: JSON.stringify({ name, email })
                    });
                    data = await response.json();
                }
                
                if (response.ok) {
                    responseDiv.className = 'response success';
                    responseDiv.innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
                } else {
                    throw new Error('Request failed: ' + response.status);
                }
            } catch (error) {
                responseDiv.className = 'response error';
                responseDiv.innerHTML = '<pre>Error: ' + error.message + '</pre>';
            } finally {
                button.disabled = false;
                button.textContent = originalText;
            }
        }
    </script>
</body>
</html>`
}

