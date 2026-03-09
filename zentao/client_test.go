package zentao

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestNewClient 测试创建新客户端
func TestNewClient(t *testing.T) {
	baseURL := "http://example.com/api/v1"
	client := NewClient(baseURL)

	if client.baseURL != baseURL {
		t.Errorf("Expected baseURL %s, got %s", baseURL, client.baseURL)
	}

	if client.httpClient == nil {
		t.Error("Expected httpClient to be initialized")
	}
}

// TestSetToken 测试设置 Token
func TestSetToken(t *testing.T) {
	client := NewClient("http://example.com")
	token := "test-token-12345"

	client.SetToken(token)

	if client.token != token {
		t.Errorf("Expected token %s, got %s", token, client.token)
	}
}

// TestCreateTokens 测试登录获取 Token
func TestCreateTokens(t *testing.T) {
	// 创建模拟服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求方法
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}

		// 验证请求路径
		if r.URL.Path != "/tokens" {
			t.Errorf("Expected path /tokens, got %s", r.URL.Path)
		}

		// 验证请求头
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("Expected Content-Type: application/json")
		}

		// 解析请求体
		var req CreateTokensRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("Failed to decode request body: %v", err)
		}

		// 验证请求参数
		if req.Account != "testuser" {
			t.Errorf("Expected account testuser, got %s", req.Account)
		}

		// 返回模拟响应
		resp := CreateTokensResponse{
			Token: "mock-token-12345",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// 创建客户端
	client := NewClient(server.URL)

	// 调用 CreateTokens
	resp, err := client.CreateTokens(&CreateTokensRequest{
		Account:  "testuser",
		Password: "testpass",
	})

	if err != nil {
		t.Fatalf("CreateTokens failed: %v", err)
	}

	if resp.Token != "mock-token-12345" {
		t.Errorf("Expected token mock-token-12345, got %s", resp.Token)
	}
}

// TestGetUser 测试获取用户信息
func TestGetUser(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/users/1" {
			t.Errorf("Expected path /users/1, got %s", r.URL.Path)
		}

		// 验证 Token 头
		token := r.Header.Get("Token")
		if token != "test-token" {
			t.Errorf("Expected token test-token, got %s", token)
		}

		resp := GetUserResponse{
			// 填充模拟数据
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	_, err := client.GetUser("1")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}
}

// TestListUsers 测试获取用户列表
func TestListUsers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/users" {
			t.Errorf("Expected path /users, got %s", r.URL.Path)
		}

		resp := ListUsersResponse{
			// 填充模拟数据
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	_, err := client.ListUsers("1", "20")
	if err != nil {
		t.Fatalf("ListUsers failed: %v", err)
	}
}

// TestListPrograms 测试获取项目集列表
func TestListPrograms(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/programs" {
			t.Errorf("Expected path /programs, got %s", r.URL.Path)
		}

		resp := ListProgramsResponse{
			// 填充模拟数据
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	_, err := client.ListPrograms()
	if err != nil {
		t.Fatalf("ListPrograms failed: %v", err)
	}
}

// TestListProducts 测试获取产品列表
func TestListProducts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/products" {
			t.Errorf("Expected path /products, got %s", r.URL.Path)
		}

		resp := ListProductsResponse{
			// 填充模拟数据
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	_, err := client.ListProducts()
	if err != nil {
		t.Fatalf("ListProducts failed: %v", err)
	}
}

// TestListProjects 测试获取项目列表
func TestListProjects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/projects" {
			t.Errorf("Expected path /projects, got %s", r.URL.Path)
		}

		resp := ListProjectsResponse{
			// 填充模拟数据
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	_, err := client.ListProjects()
	if err != nil {
		t.Fatalf("ListProjects failed: %v", err)
	}
}

// TestGetTask 测试获取任务详情
func TestGetTask(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/tasks/1" {
			t.Errorf("Expected path /tasks/1, got %s", r.URL.Path)
		}

		resp := GetTaskResponse{
			// 填充模拟数据
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	_, err := client.GetTask("1")
	if err != nil {
		t.Fatalf("GetTask failed: %v", err)
	}
}

// TestGetBug 测试获取 Bug 详情
func TestGetBug(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/bugs/1" {
			t.Errorf("Expected path /bugs/1, got %s", r.URL.Path)
		}

		resp := GetBugResponse{
			// 填充模拟数据
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	_, err := client.GetBug("1")
	if err != nil {
		t.Fatalf("GetBug failed: %v", err)
	}
}

// TestDoRequestWithoutToken 测试不带 Token 的请求
func TestDoRequestWithoutToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Token")
		if token != "" {
			t.Errorf("Expected no token, got %s", token)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	resp, err := client.doRequest("GET", "/test", nil)
	if err != nil {
		t.Fatalf("doRequest failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
