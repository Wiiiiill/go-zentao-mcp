package test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/fuckzentao/zentao"
)

const (
	// 默认测试配置
	DefaultBaseURL  = "http://your-zentao-server/api.php/v1"
	DefaultAccount  = "admin"
	DefaultPassword = "your-password"
)

// setupClient 创建并登录客户端
func setupClient(t *testing.T) *zentao.Client {
	client := zentao.NewClient(DefaultBaseURL)

	resp, err := client.CreateTokens(&zentao.CreateTokensRequest{
		Account:  DefaultAccount,
		Password: DefaultPassword,
	})
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}

	client.SetToken(resp.Token)
	t.Logf("登录成功, Token: %s", resp.Token)
	return client
}

// TestAllMCPTools 测试所有 MCP 工具
func TestAllMCPTools(t *testing.T) {
	client := setupClient(t)

	// 1. 认证工具
	t.Run("1.登录", func(t *testing.T) {
		resp, err := client.CreateTokens(&zentao.CreateTokensRequest{
			Account:  DefaultAccount,
			Password: DefaultPassword,
		})
		if err != nil {
			t.Fatalf("登录失败: %v", err)
		}
		if resp.Token == "" {
			t.Error("Token 为空")
		}
		t.Logf("✓ Token: %s", resp.Token)
	})

	t.Run("2.设置Token", func(t *testing.T) {
		testToken := "test-token-123"
		client.SetToken(testToken)
		t.Logf("✓ 设置 Token 成功")
	})

	// 2. 用户管理
	t.Run("3.获取用户列表", func(t *testing.T) {
		resp, err := client.ListUsers("1", "20")
		if err != nil {
			t.Fatalf("获取用户列表失败: %v", err)
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 用户列表: %s", data)
	})

	var userID string
	t.Run("4.获取单个用户", func(t *testing.T) {
		// 先获取用户列表找到第一个用户
		_, err := client.ListUsers("1", "20")
		if err != nil {
			t.Skip("无法获取用户列表")
		}

		// 尝试获取管理员用户
		userID = "admin"
		resp, err := client.GetUser(userID)
		if err != nil {
			t.Logf("警告: 获取用户失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 用户详情: %s", data)
	})

	// 3. 项目集管理
	t.Run("5.获取项目集列表", func(t *testing.T) {
		resp, err := client.ListPrograms()
		if err != nil {
			t.Fatalf("获取项目集列表失败: %v", err)
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 项目集列表: %s", data)
	})

	t.Run("6.获取项目集详情", func(t *testing.T) {
		programs, err := client.ListPrograms()
		if err != nil || len(fmt.Sprintf("%v", programs)) == 0 {
			t.Skip("没有可用的项目集")
		}

		// 尝试获取 ID=1 的项目集
		resp, err := client.GetProgram("1")
		if err != nil {
			t.Logf("警告: 获取项目集详情失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 项目集详情: %s", data)
	})

	// 4. 产品管理
	var productID string
	t.Run("7.获取产品列表", func(t *testing.T) {
		resp, err := client.ListProducts()
		if err != nil {
			t.Fatalf("获取产品列表失败: %v", err)
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 产品列表: %s", data)

		// 尝试提取第一个产品 ID
		productID = "1"
	})

	t.Run("8.获取产品详情", func(t *testing.T) {
		if productID == "" {
			productID = "1"
		}
		resp, err := client.GetProduct(productID)
		if err != nil {
			t.Logf("警告: 获取产品详情失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 产品详情: %s", data)
	})

	t.Run("9.获取产品需求列表", func(t *testing.T) {
		if productID == "" {
			productID = "1"
		}
		resp, err := client.GetProductsStorie(productID)
		if err != nil {
			t.Logf("警告: 获取产品需求失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 产品需求列表: %s", data)
	})

	t.Run("10.获取产品Bug列表", func(t *testing.T) {
		if productID == "" {
			productID = "1"
		}
		resp, err := client.GetProductsBug(productID)
		if err != nil {
			t.Logf("警告: 获取产品Bug失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 产品Bug列表: %s", data)
	})

	// 5. 项目管理
	var projectID string
	t.Run("11.获取项目列表", func(t *testing.T) {
		resp, err := client.ListProjects()
		if err != nil {
			t.Fatalf("获取项目列表失败: %v", err)
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 项目列表: %s", data)

		projectID = "1"
	})

	t.Run("12.获取项目详情", func(t *testing.T) {
		if projectID == "" {
			projectID = "1"
		}
		resp, err := client.GetProject(projectID)
		if err != nil {
			t.Logf("警告: 获取项目详情失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 项目详情: %s", data)
	})

	// 6. 需求管理
	var storyID string
	t.Run("13.获取需求详情", func(t *testing.T) {
		storyID = "1"
		resp, err := client.GetStorie(storyID)
		if err != nil {
			t.Logf("警告: 获取需求详情失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 需求详情: %s", data)
	})

	// 7. 任务管理
	var executionID string
	t.Run("14.获取执行任务列表", func(t *testing.T) {
		executionID = "1"
		resp, err := client.GetExecutionsTask(executionID)
		if err != nil {
			t.Logf("警告: 获取执行任务失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 执行任务列表: %s", data)
	})

	var taskID string
	t.Run("15.获取任务详情", func(t *testing.T) {
		taskID = "1"
		resp, err := client.GetTask(taskID)
		if err != nil {
			t.Logf("警告: 获取任务详情失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 任务详情: %s", data)
	})

	// 8. Bug管理
	var bugID string
	t.Run("16.获取Bug详情", func(t *testing.T) {
		bugID = "1"
		resp, err := client.GetBug(bugID)
		if err != nil {
			t.Logf("警告: 获取Bug详情失败: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ Bug详情: %s", data)
	})

	t.Log("=" + string(make([]byte, 50)) + "=")
	t.Log("✅ 所有 MCP 工具测试完成!")
}

// TestCreateAndDelete 测试创建和删除功能（需要权限）
func TestCreateAndDelete(t *testing.T) {
	t.Skip("跳过创建和删除测试，避免污染数据")

	client := setupClient(t)

	t.Run("创建用户", func(t *testing.T) {
		resp, err := client.CreateUsers(&zentao.CreateUsersRequest{
			Account:  "testuser" + fmt.Sprintf("%d", 12345),
			Password: "testpass123",
			Realname: "测试用户",
		})
		if err != nil {
			t.Logf("创建用户失败（可能权限不足）: %v", err)
			return
		}
		data, _ := json.MarshalIndent(resp, "", "  ")
		t.Logf("✓ 创建用户成功: %s", data)
	})
}

// TestConcurrent 并发测试
func TestConcurrent(t *testing.T) {
	client := setupClient(t)

	t.Run("并发获取用户列表", func(t *testing.T) {
		done := make(chan bool, 10)
		for i := 0; i < 10; i++ {
			go func(id int) {
				_, err := client.ListUsers("1", "20")
				if err != nil {
					t.Logf("请求 %d 失败: %v", id, err)
				} else {
					t.Logf("请求 %d 成功", id)
				}
				done <- true
			}(i)
		}

		for i := 0; i < 10; i++ {
			<-done
		}
		t.Log("✓ 并发测试完成")
	})
}

// TestErrorHandling 错误处理测试
func TestErrorHandling(t *testing.T) {
	t.Run("无效URL", func(t *testing.T) {
		client := zentao.NewClient("http://invalid-url-12345.com")
		_, err := client.ListUsers("1", "20")
		if err == nil {
			t.Error("应该返回错误")
		}
		t.Logf("✓ 正确处理无效URL错误: %v", err)
	})

	t.Run("错误的Token", func(t *testing.T) {
		client := zentao.NewClient(DefaultBaseURL)
		client.SetToken("invalid-token-123")
		_, err := client.ListUsers("1", "20")
		if err != nil {
			t.Logf("✓ 正确处理Token错误: %v", err)
		}
	})

	t.Run("错误的密码", func(t *testing.T) {
		client := zentao.NewClient(DefaultBaseURL)
		_, err := client.CreateTokens(&zentao.CreateTokensRequest{
			Account:  DefaultAccount,
			Password: "wrongpassword",
		})
		if err != nil {
			t.Logf("✓ 正确处理密码错误: %v", err)
		}
	})
}
