package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/fuckzentao/zentao"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var zentaoClient *zentao.Client

// 初始化禅道客户端
func initZentaoClient() {
	baseURL := os.Getenv("ZENTAO_BASE_URL")
	if baseURL == "" {
		baseURL = "http://222.186.21.167:8083/api.php/v1"
	}
	zentaoClient = zentao.NewClient(baseURL)

	// 如果提供了账号密码环境变量，自动登录
	account := os.Getenv("ZENTAO_ACCOUNT")
	password := os.Getenv("ZENTAO_PASSWORD")

	if account != "" && password != "" {
		log.Printf("检测到环境变量 ZENTAO_ACCOUNT，尝试自动登录...")
		resp, err := zentaoClient.CreateTokens(&zentao.CreateTokensRequest{
			Account:  account,
			Password: password,
		})
		if err != nil {
			log.Printf("警告: 自动登录失败: %v", err)
			log.Printf("您仍可以通过 zentao_login 工具手动登录")
		} else {
			zentaoClient.SetToken(resp.Token)
			log.Printf("✓ 自动登录成功！Token: %s", resp.Token)
		}
	} else {
		log.Printf("未设置 ZENTAO_ACCOUNT/ZENTAO_PASSWORD 环境变量")
		log.Printf("请使用 zentao_login 工具手动登录，或设置环境变量以启用自动登录")
	}
}

func main() {
	initZentaoClient()

	// 创建 MCP 服务器
	s := server.NewMCPServer(
		"zentao-mcp-server",
		"1.0.0",
	)

	// 注册所有工具
	registerAllTools(s)

	// 启动服务器
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func registerAllTools(s *server.MCPServer) {
	registerAuthTools(s)      // 认证 (2个)
	registerUserTools(s)      // 用户 (5个)
	registerProgramTools(s)   // 项目集 (5个)
	registerProductTools(s)   // 产品 (17个)
	registerStoryTools(s)     // 需求 (8个)
	registerProjectTools(s)   // 项目 (6个)
	registerBuildTools(s)     // 版本 (7个)
	registerExecutionTools(s) // 执行 (5个)
	registerTaskTools(s)      // 任务 (5个)
	registerBugTools(s)       // Bug (5个)
	registerTestcaseTools(s)  // 测试用例 (5个)
	registerTesttaskTools(s)  // 测试单 (3个)
	registerFeedbackTools(s)  // 反馈 (7个)
	registerTicketTools(s)    // 工单 (5个)

	log.Printf("✓ 已注册 82 个 MCP 工具")
}

func addTool(s *server.MCPServer, name, desc string, props map[string]interface{}, required []string, handler server.ToolHandlerFunc) {
	tool := mcp.Tool{
		Name:        name,
		Description: desc,
		InputSchema: mcp.ToolInputSchema{
			Type:       "object",
			Properties: props,
			Required:   required,
		},
	}
	s.AddTool(tool, handler)
}

func registerAuthTools(s *server.MCPServer) {
	// 登录获取Token
	addTool(s, "zentao_login", "登录禅道系统获取访问Token",
		map[string]interface{}{
			"account": map[string]interface{}{
				"type": "string", "description": "登录账号",
			},
			"password": map[string]interface{}{
				"type": "string", "description": "登录密码",
			},
		},
		[]string{"account", "password"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			account := arguments["account"].(string)
			password := arguments["password"].(string)

			resp, err := zentaoClient.CreateTokens(&zentao.CreateTokensRequest{
				Account:  account,
				Password: password,
			})
			if err != nil {
				return nil, fmt.Errorf("登录失败: %w", err)
			}

			zentaoClient.SetToken(resp.Token)
			return mcp.NewToolResultText(fmt.Sprintf("登录成功！Token: %s", resp.Token)), nil
		})

	// 设置Token
	addTool(s, "zentao_set_token", "设置禅道访问Token",
		map[string]interface{}{
			"token": map[string]interface{}{
				"type": "string", "description": "访问Token",
			},
		},
		[]string{"token"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			token := arguments["token"].(string)
			zentaoClient.SetToken(token)
			return mcp.NewToolResultText("Token设置成功"), nil
		})
}

func registerUserTools(s *server.MCPServer) {
	// 获取单个用户信息
	addTool(s, "zentao_get_user", "获取指定用户的详细信息",
		map[string]interface{}{
			"user_id": map[string]interface{}{
				"type": "string", "description": "用户ID",
			},
		},
		[]string{"user_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			userID := arguments["user_id"].(string)
			resp, err := zentaoClient.GetUser(userID)
			if err != nil {
				return nil, fmt.Errorf("获取用户失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取用户列表
	addTool(s, "zentao_list_users", "获取用户列表",
		map[string]interface{}{
			"page":  map[string]interface{}{"type": "string", "description": "页码"},
			"limit": map[string]interface{}{"type": "string", "description": "每页数量"},
		},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			page := "1"
			limit := "20"
			if p, ok := arguments["page"].(string); ok {
				page = p
			}
			if l, ok := arguments["limit"].(string); ok {
				limit = l
			}
			resp, err := zentaoClient.ListUsers(page, limit)
			if err != nil {
				return nil, fmt.Errorf("获取用户列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建用户
	addTool(s, "zentao_create_user", "创建新用户",
		map[string]interface{}{
			"account": map[string]interface{}{
				"type": "string", "description": "登录账号",
			},
			"password": map[string]interface{}{
				"type": "string", "description": "登录密码",
			},
			"realname": map[string]interface{}{
				"type": "string", "description": "真实姓名",
			},
		},
		[]string{"account", "password"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			account := arguments["account"].(string)
			password := arguments["password"].(string)

			req := &zentao.CreateUsersRequest{
				Account:  account,
				Password: password,
			}
			if realname, ok := arguments["realname"]; ok {
				req.Realname = realname.(string)
			}

			resp, err := zentaoClient.CreateUsers(req)
			if err != nil {
				return nil, fmt.Errorf("创建用户失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新用户
	addTool(s, "zentao_update_user", "更新用户信息",
		map[string]interface{}{
			"user_id": map[string]interface{}{
				"type": "string", "description": "用户ID",
			},
		},
		[]string{"user_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			userID := arguments["user_id"].(string)
			resp, err := zentaoClient.UpdateUsers(userID, &zentao.UpdateUsersRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新用户失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除用户
	addTool(s, "zentao_delete_user", "删除指定用户",
		map[string]interface{}{
			"user_id": map[string]interface{}{
				"type": "string", "description": "用户ID",
			},
		},
		[]string{"user_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			userID := arguments["user_id"].(string)
			resp, err := zentaoClient.DeleteUsers(userID)
			if err != nil {
				return nil, fmt.Errorf("删除用户失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

func registerProgramTools(s *server.MCPServer) {
	// 获取项目集列表
	addTool(s, "zentao_list_programs", "获取项目集列表",
		map[string]interface{}{},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			resp, err := zentaoClient.ListPrograms()
			if err != nil {
				return nil, fmt.Errorf("获取项目集列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取项目集详情
	addTool(s, "zentao_get_program", "获取项目集详细信息",
		map[string]interface{}{
			"program_id": map[string]interface{}{
				"type": "string", "description": "项目集ID",
			},
		},
		[]string{"program_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			programID := arguments["program_id"].(string)
			resp, err := zentaoClient.GetProgram(programID)
			if err != nil {
				return nil, fmt.Errorf("获取项目集失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建项目集
	addTool(s, "zentao_create_program", "创建项目集",
		map[string]interface{}{},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			resp, err := zentaoClient.CreatePrograms(&zentao.CreateProgramsRequest{})
			if err != nil {
				return nil, fmt.Errorf("创建项目集失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新项目集
	addTool(s, "zentao_update_program", "更新项目集",
		map[string]interface{}{
			"program_id": map[string]interface{}{
				"type": "string", "description": "项目集ID",
			},
		},
		[]string{"program_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			programID := arguments["program_id"].(string)
			resp, err := zentaoClient.UpdatePrograms(programID, &zentao.UpdateProgramsRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新项目集失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除项目集
	addTool(s, "zentao_delete_program", "删除项目集",
		map[string]interface{}{
			"program_id": map[string]interface{}{
				"type": "string", "description": "项目集ID",
			},
		},
		[]string{"program_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			programID := arguments["program_id"].(string)
			resp, err := zentaoClient.DeletePrograms(programID)
			if err != nil {
				return nil, fmt.Errorf("删除项目集失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

func registerProductTools(s *server.MCPServer) {
	// 获取产品列表
	addTool(s, "zentao_list_products", "获取产品列表",
		map[string]interface{}{},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			resp, err := zentaoClient.ListProducts()
			if err != nil {
				return nil, fmt.Errorf("获取产品列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取产品详情
	addTool(s, "zentao_get_product", "获取产品详细信息",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.GetProduct(productID)
			if err != nil {
				return nil, fmt.Errorf("获取产品失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建产品
	addTool(s, "zentao_create_product", "创建产品",
		map[string]interface{}{
			"name": map[string]interface{}{
				"type": "string", "description": "产品名称",
			},
			"code": map[string]interface{}{
				"type": "string", "description": "产品代号",
			},
			"program": map[string]interface{}{
				"type": "string", "description": "所属项目集",
			},
			"line": map[string]interface{}{
				"type": "string", "description": "所属产品线",
			},
			"type": map[string]interface{}{
				"type": "string", "description": "产品类型(normal 正常 | branch 多分支 | platform 多平台)",
			},
			"desc": map[string]interface{}{
				"type": "string", "description": "产品描述",
			},
			"acl": map[string]interface{}{
				"type": "string", "description": "访问控制（open 公开 | private 私有）",
			},
		},
		[]string{"name", "code"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			req := &zentao.CreateProductsRequest{}

			if name, ok := arguments["name"].(string); ok {
				req.Name = name
			}
			if code, ok := arguments["code"].(string); ok {
				// code 在 JSON 中是 int，但这里用 string 接收后转换
				if codeInt, err := strconv.Atoi(code); err == nil {
					req.Code = codeInt
				}
			}
			if program, ok := arguments["program"].(string); ok {
				if programInt, err := strconv.Atoi(program); err == nil {
					req.Program = programInt
				}
			}
			if line, ok := arguments["line"].(string); ok {
				if lineInt, err := strconv.Atoi(line); err == nil {
					req.Line = lineInt
				}
			}
			if typ, ok := arguments["type"].(string); ok {
				req.Type = typ
			}
			if desc, ok := arguments["desc"].(string); ok {
				req.Desc = desc
			}
			if acl, ok := arguments["acl"].(string); ok {
				req.Acl = acl
			}

			resp, err := zentaoClient.CreateProducts(req)
			if err != nil {
				return nil, fmt.Errorf("创建产品失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新产品
	addTool(s, "zentao_update_product", "更新产品",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.UpdateProduct(productID, &zentao.UpdateProductRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新产品失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除产品
	addTool(s, "zentao_delete_product", "删除产品",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.DeleteProduct(productID)
			if err != nil {
				return nil, fmt.Errorf("删除产品失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取产品发布列表
	addTool(s, "zentao_list_product_releases", "获取产品发布列表",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.GetProductsRelease(productID)
			if err != nil {
				return nil, fmt.Errorf("获取产品发布列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建产品计划
	addTool(s, "zentao_create_product_plan", "创建产品计划",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.CreateProductsPlans(productID, &zentao.CreateProductsPlansRequest{})
			if err != nil {
				return nil, fmt.Errorf("创建产品计划失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取产品计划列表
	addTool(s, "zentao_list_product_plans", "获取产品计划列表",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.GetProductsPlan(productID)
			if err != nil {
				return nil, fmt.Errorf("获取产品计划列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取计划详情
	addTool(s, "zentao_get_product_plan", "获取计划详情",
		map[string]interface{}{
			"plan_id": map[string]interface{}{
				"type": "string", "description": "计划ID",
			},
		},
		[]string{"plan_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			planID := arguments["plan_id"].(string)
			resp, err := zentaoClient.GetProductplan(planID)
			if err != nil {
				return nil, fmt.Errorf("获取计划详情失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新产品计划
	addTool(s, "zentao_update_product_plan", "更新产品计划",
		map[string]interface{}{
			"plan_id": map[string]interface{}{
				"type": "string", "description": "计划ID",
			},
		},
		[]string{"plan_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			planID := arguments["plan_id"].(string)
			resp, err := zentaoClient.UpdateProductplans(planID, &zentao.UpdateProductplansRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新产品计划失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除产品计划
	addTool(s, "zentao_delete_product_plan", "删除产品计划",
		map[string]interface{}{
			"plan_id": map[string]interface{}{
				"type": "string", "description": "计划ID",
			},
		},
		[]string{"plan_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			planID := arguments["plan_id"].(string)
			resp, err := zentaoClient.DeleteProductsplan(planID)
			if err != nil {
				return nil, fmt.Errorf("删除产品计划失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 产品计划关联需求
	addTool(s, "zentao_link_plan_stories", "产品计划关联需求",
		map[string]interface{}{
			"plan_id": map[string]interface{}{
				"type": "string", "description": "计划ID",
			},
		},
		[]string{"plan_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			planID := arguments["plan_id"].(string)
			resp, err := zentaoClient.CreateProductplansLinkstories(planID, &zentao.CreateProductplansLinkstoriesRequest{})
			if err != nil {
				return nil, fmt.Errorf("关联需求失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 产品计划取消关联需求
	addTool(s, "zentao_unlink_plan_stories", "产品计划取消关联需求",
		map[string]interface{}{
			"plan_id": map[string]interface{}{
				"type": "string", "description": "计划ID",
			},
		},
		[]string{"plan_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			planID := arguments["plan_id"].(string)
			resp, err := zentaoClient.CreateProductplansUnlinkstories(planID, &zentao.CreateProductplansUnlinkstoriesRequest{})
			if err != nil {
				return nil, fmt.Errorf("取消关联需求失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 产品计划关联Bug
	addTool(s, "zentao_link_plan_bugs", "产品计划关联Bug",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.CreateProductsLinkbugs(productID, &zentao.CreateProductsLinkbugsRequest{})
			if err != nil {
				return nil, fmt.Errorf("关联Bug失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 产品计划取消关联Bug
	addTool(s, "zentao_unlink_plan_bugs", "产品计划取消关联Bug",
		map[string]interface{}{
			"plan_id": map[string]interface{}{
				"type": "string", "description": "计划ID",
			},
		},
		[]string{"plan_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			planID := arguments["plan_id"].(string)
			resp, err := zentaoClient.CreateProductplansUnlinkbugs(planID, &zentao.CreateProductplansUnlinkbugsRequest{})
			if err != nil {
				return nil, fmt.Errorf("取消关联Bug失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

func registerProjectTools(s *server.MCPServer) {
	// 获取项目列表
	addTool(s, "zentao_list_projects", "获取项目列表",
		map[string]interface{}{},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			resp, err := zentaoClient.ListProjects()
			if err != nil {
				return nil, fmt.Errorf("获取项目列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取项目详情
	addTool(s, "zentao_get_project", "获取项目详细信息",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.GetProject(projectID)
			if err != nil {
				return nil, fmt.Errorf("获取项目失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建项目
	addTool(s, "zentao_create_project", "创建项目",
		map[string]interface{}{
			"name": map[string]interface{}{
				"type": "string", "description": "项目名称",
			},
			"begin": map[string]interface{}{
				"type": "string", "description": "计划开始日期",
			},
			"end": map[string]interface{}{
				"type": "string", "description": "计划结束日期",
			},
			"products": map[string]interface{}{
				"type": "array", "description": "关联产品，比如 [1, 2]，不能为空",
			},
			"code": map[string]interface{}{
				"type": "string", "description": "项目编号",
			},
			"model": map[string]interface{}{
				"type": "string", "description": "项目模型，默认为scrum",
			},
			"parent": map[string]interface{}{
				"type": "string", "description": "所属项目集，默认为0",
			},
		},
		[]string{"name", "begin", "end", "products", "code"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			req := &zentao.CreateProjectsRequest{}

			if name, ok := arguments["name"].(string); ok {
				req.Name = name
			}
			if begin, ok := arguments["begin"].(string); ok {
				req.Begin = begin
			}
			if end, ok := arguments["end"].(string); ok {
				req.End = end
			}
			if products, ok := arguments["products"].([]interface{}); ok {
				req.Products = products
			}
			if code, ok := arguments["code"].(string); ok {
				req.Code = code
			}
			if model, ok := arguments["model"].(string); ok {
				req.Model = model
			}
			if parent, ok := arguments["parent"].(string); ok {
				if parentInt, err := strconv.Atoi(parent); err == nil {
					req.Parent = parentInt
				}
			}

			resp, err := zentaoClient.CreateProjects(req)
			if err != nil {
				return nil, fmt.Errorf("创建项目失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新项目
	addTool(s, "zentao_update_project", "更新项目",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.UpdateProjects(projectID, &zentao.UpdateProjectsRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新项目失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除项目
	addTool(s, "zentao_delete_project", "删除项目",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.DeleteProjects(projectID)
			if err != nil {
				return nil, fmt.Errorf("删除项目失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取项目发布列表
	addTool(s, "zentao_list_project_releases", "获取项目发布列表",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.GetProjectsRelease(projectID)
			if err != nil {
				return nil, fmt.Errorf("获取项目发布列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

func registerStoryTools(s *server.MCPServer) {
	// 获取需求详情
	addTool(s, "zentao_get_story", "获取需求详细信息",
		map[string]interface{}{
			"story_id": map[string]interface{}{
				"type": "string", "description": "需求ID",
			},
		},
		[]string{"story_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			storyID := arguments["story_id"].(string)
			resp, err := zentaoClient.GetStorie(storyID)
			if err != nil {
				return nil, fmt.Errorf("获取需求失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取产品需求列表
	addTool(s, "zentao_list_product_stories", "获取产品的需求列表",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.GetProductsStorie(productID)
			if err != nil {
				return nil, fmt.Errorf("获取需求列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建需求
	addTool(s, "zentao_create_story", "创建需求",
		map[string]interface{}{
			"title": map[string]interface{}{
				"type": "string", "description": "需求标题",
			},
			"product": map[string]interface{}{
				"type": "string", "description": "所属产品",
			},
			"pri": map[string]interface{}{
				"type": "string", "description": "优先级",
			},
			"category": map[string]interface{}{
				"type": "string", "description": "需求类型",
			},
			"spec": map[string]interface{}{
				"type": "string", "description": "需求描述",
			},
			"verify": map[string]interface{}{
				"type": "string", "description": "验收标准",
			},
			"source": map[string]interface{}{
				"type": "string", "description": "需求来源",
			},
			"sourceNote": map[string]interface{}{
				"type": "string", "description": "来源备注",
			},
			"estimate": map[string]interface{}{
				"type": "string", "description": "预计工时",
			},
			"keywords": map[string]interface{}{
				"type": "string", "description": "关键词",
			},
		},
		[]string{"title", "product", "pri", "category"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			req := &zentao.CreateStoriesRequest{}

			if title, ok := arguments["title"].(string); ok {
				req.Title = title
			}
			if product, ok := arguments["product"].(string); ok {
				if productInt, err := strconv.Atoi(product); err == nil {
					req.Product = productInt
				}
			}
			if pri, ok := arguments["pri"].(string); ok {
				if priInt, err := strconv.Atoi(pri); err == nil {
					req.Pri = priInt
				}
			}
			if category, ok := arguments["category"].(string); ok {
				req.Category = category
			}
			if spec, ok := arguments["spec"].(string); ok {
				req.Spec = spec
			}
			if verify, ok := arguments["verify"].(string); ok {
				req.Verify = verify
			}
			if source, ok := arguments["source"].(string); ok {
				req.Source = source
			}
			if sourceNote, ok := arguments["sourceNote"].(string); ok {
				req.Sourcenote = sourceNote
			}
			if estimate, ok := arguments["estimate"].(string); ok {
				if estimateFloat, err := strconv.ParseFloat(estimate, 64); err == nil {
					req.Estimate = estimateFloat
				}
			}
			if keywords, ok := arguments["keywords"].(string); ok {
				req.Keywords = keywords
			}

			resp, err := zentaoClient.CreateStories(req)
			if err != nil {
				return nil, fmt.Errorf("创建需求失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新需求
	addTool(s, "zentao_update_story", "更新需求",
		map[string]interface{}{
			"story_id": map[string]interface{}{
				"type": "string", "description": "需求ID",
			},
		},
		[]string{"story_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			storyID := arguments["story_id"].(string)
			resp, err := zentaoClient.UpdateStories(storyID, &zentao.UpdateStoriesRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新需求失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除需求
	addTool(s, "zentao_delete_story", "删除需求",
		map[string]interface{}{
			"story_id": map[string]interface{}{
				"type": "string", "description": "需求ID",
			},
		},
		[]string{"story_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			storyID := arguments["story_id"].(string)
			resp, err := zentaoClient.DeleteStories(storyID)
			if err != nil {
				return nil, fmt.Errorf("删除需求失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 变更需求
	addTool(s, "zentao_change_story", "变更需求",
		map[string]interface{}{
			"story_id": map[string]interface{}{
				"type": "string", "description": "需求ID",
			},
		},
		[]string{"story_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			storyID := arguments["story_id"].(string)
			resp, err := zentaoClient.CreateStoriesChange(storyID, &zentao.CreateStoriesChangeRequest{})
			if err != nil {
				return nil, fmt.Errorf("变更需求失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取项目需求列表
	addTool(s, "zentao_list_project_stories", "获取项目需求列表",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.GetProjectsStorie(projectID)
			if err != nil {
				return nil, fmt.Errorf("获取项目需求列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取执行需求列表
	addTool(s, "zentao_list_execution_stories", "获取执行需求列表",
		map[string]interface{}{
			"execution_id": map[string]interface{}{
				"type": "string", "description": "执行ID",
			},
		},
		[]string{"execution_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			executionID := arguments["execution_id"].(string)
			resp, err := zentaoClient.GetExecutionsStorie(executionID)
			if err != nil {
				return nil, fmt.Errorf("获取执行需求列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

func registerTaskTools(s *server.MCPServer) {
	// 获取任务详情
	addTool(s, "zentao_get_task", "获取任务详细信息",
		map[string]interface{}{
			"task_id": map[string]interface{}{
				"type": "string", "description": "任务ID",
			},
		},
		[]string{"task_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			taskID := arguments["task_id"].(string)
			resp, err := zentaoClient.GetTask(taskID)
			if err != nil {
				return nil, fmt.Errorf("获取任务失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取执行任务列表
	addTool(s, "zentao_list_execution_tasks", "获取执行的任务列表",
		map[string]interface{}{
			"execution_id": map[string]interface{}{
				"type": "string", "description": "执行ID",
			},
		},
		[]string{"execution_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			executionID := arguments["execution_id"].(string)
			resp, err := zentaoClient.GetExecutionsTask(executionID)
			if err != nil {
				return nil, fmt.Errorf("获取任务列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建任务
	addTool(s, "zentao_create_task", "创建任务",
		map[string]interface{}{
			"execution_id": map[string]interface{}{
				"type": "string", "description": "执行ID",
			},
		},
		[]string{"execution_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			executionID := arguments["execution_id"].(string)
			resp, err := zentaoClient.CreateExecutionsTasks(executionID, &zentao.CreateExecutionsTasksRequest{})
			if err != nil {
				return nil, fmt.Errorf("创建任务失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新任务
	addTool(s, "zentao_update_task", "更新任务",
		map[string]interface{}{
			"task_id": map[string]interface{}{
				"type": "string", "description": "任务ID",
			},
		},
		[]string{"task_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			taskID := arguments["task_id"].(string)
			resp, err := zentaoClient.UpdateTasks(taskID, &zentao.UpdateTasksRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新任务失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除任务
	addTool(s, "zentao_delete_task", "删除任务",
		map[string]interface{}{
			"task_id": map[string]interface{}{
				"type": "string", "description": "任务ID",
			},
		},
		[]string{"task_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			taskID := arguments["task_id"].(string)
			resp, err := zentaoClient.DeleteTasks(taskID)
			if err != nil {
				return nil, fmt.Errorf("删除任务失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

func registerBugTools(s *server.MCPServer) {
	// 获取Bug详情
	addTool(s, "zentao_get_bug", "获取Bug详细信息",
		map[string]interface{}{
			"bug_id": map[string]interface{}{
				"type": "string", "description": "Bug ID",
			},
		},
		[]string{"bug_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			bugID := arguments["bug_id"].(string)
			resp, err := zentaoClient.GetBug(bugID)
			if err != nil {
				return nil, fmt.Errorf("获取Bug失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取产品Bug列表
	addTool(s, "zentao_list_product_bugs", "获取产品的Bug列表",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.GetProductsBug(productID)
			if err != nil {
				return nil, fmt.Errorf("获取Bug列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建Bug
	addTool(s, "zentao_create_bug", "创建Bug",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.CreateProductsBugs(productID, &zentao.CreateProductsBugsRequest{})
			if err != nil {
				return nil, fmt.Errorf("创建Bug失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新Bug
	addTool(s, "zentao_update_bug", "更新Bug",
		map[string]interface{}{
			"bug_id": map[string]interface{}{
				"type": "string", "description": "Bug ID",
			},
		},
		[]string{"bug_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			bugID := arguments["bug_id"].(string)
			resp, err := zentaoClient.UpdateBugs(bugID, &zentao.UpdateBugsRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新Bug失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除Bug
	addTool(s, "zentao_delete_bug", "删除Bug",
		map[string]interface{}{
			"bug_id": map[string]interface{}{
				"type": "string", "description": "Bug ID",
			},
		},
		[]string{"bug_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			bugID := arguments["bug_id"].(string)
			resp, err := zentaoClient.DeleteBugs(bugID)
			if err != nil {
				return nil, fmt.Errorf("删除Bug失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

// ============= 版本管理 (7个) =============
func registerBuildTools(s *server.MCPServer) {
	// 获取项目版本列表
	addTool(s, "zentao_list_project_builds", "获取项目版本列表",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.GetProjectsBuild(projectID)
			if err != nil {
				return nil, fmt.Errorf("获取项目版本列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取执行版本列表
	addTool(s, "zentao_list_execution_builds", "获取执行版本列表",
		map[string]interface{}{
			"execution_id": map[string]interface{}{
				"type": "string", "description": "执行ID",
			},
		},
		[]string{"execution_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			executionID := arguments["execution_id"].(string)
			resp, err := zentaoClient.GetExecutionsBuild(executionID)
			if err != nil {
				return nil, fmt.Errorf("获取执行版本列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取版本详情
	addTool(s, "zentao_get_build", "获取版本详情",
		map[string]interface{}{
			"build_id": map[string]interface{}{
				"type": "string", "description": "版本ID",
			},
		},
		[]string{"build_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			buildID := arguments["build_id"].(string)
			resp, err := zentaoClient.GetBuild(buildID)
			if err != nil {
				return nil, fmt.Errorf("获取版本详情失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建版本
	addTool(s, "zentao_create_build", "创建版本",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
			"execution": map[string]interface{}{
				"type": "string", "description": "所属执行",
			},
			"product": map[string]interface{}{
				"type": "string", "description": "所属产品",
			},
			"name": map[string]interface{}{
				"type": "string", "description": "版本名称",
			},
			"builder": map[string]interface{}{
				"type": "string", "description": "构建者",
			},
			"branch": map[string]interface{}{
				"type": "string", "description": "所属分支",
			},
			"date": map[string]interface{}{
				"type": "string", "description": "打包日期",
			},
			"scmPath": map[string]interface{}{
				"type": "string", "description": "源代码地址",
			},
			"filePath": map[string]interface{}{
				"type": "string", "description": "下载地址",
			},
			"desc": map[string]interface{}{
				"type": "string", "description": "版本描述",
			},
		},
		[]string{"project_id", "execution", "product", "name", "builder"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			req := &zentao.CreateProjectsBuildsRequest{}

			if execution, ok := arguments["execution"].(string); ok {
				if executionInt, err := strconv.Atoi(execution); err == nil {
					req.Execution = executionInt
				}
			}
			if product, ok := arguments["product"].(string); ok {
				if productInt, err := strconv.Atoi(product); err == nil {
					req.Product = productInt
				}
			}
			if name, ok := arguments["name"].(string); ok {
				req.Name = name
			}
			if builder, ok := arguments["builder"].(string); ok {
				req.Builder = builder
			}
			if branch, ok := arguments["branch"].(string); ok {
				if branchInt, err := strconv.Atoi(branch); err == nil {
					req.Branch = branchInt
				}
			}
			if date, ok := arguments["date"].(string); ok {
				req.Date = date
			}
			if scmPath, ok := arguments["scmPath"].(string); ok {
				req.Scmpath = scmPath
			}
			if filePath, ok := arguments["filePath"].(string); ok {
				req.Filepath = filePath
			}
			if desc, ok := arguments["desc"].(string); ok {
				req.Desc = desc
			}

			resp, err := zentaoClient.CreateProjectsBuilds(projectID, req)
			if err != nil {
				return nil, fmt.Errorf("创建版本失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新版本
	addTool(s, "zentao_update_build", "更新版本",
		map[string]interface{}{
			"build_id": map[string]interface{}{
				"type": "string", "description": "版本ID",
			},
		},
		[]string{"build_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			buildID := arguments["build_id"].(string)
			resp, err := zentaoClient.UpdateBuilds(buildID)
			if err != nil {
				return nil, fmt.Errorf("更新版本失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除版本
	addTool(s, "zentao_delete_build", "删除版本",
		map[string]interface{}{
			"build_id": map[string]interface{}{
				"type": "string", "description": "版本ID",
			},
		},
		[]string{"build_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			buildID := arguments["build_id"].(string)
			resp, err := zentaoClient.DeleteBuilds(buildID)
			if err != nil {
				return nil, fmt.Errorf("删除版本失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

// ============= 执行管理 (5个) =============
func registerExecutionTools(s *server.MCPServer) {
	// 获取项目执行列表
	addTool(s, "zentao_list_project_executions", "获取项目执行列表",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.GetProjectsExecution(projectID)
			if err != nil {
				return nil, fmt.Errorf("获取项目执行列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取执行详情
	addTool(s, "zentao_get_execution", "获取执行详情",
		map[string]interface{}{
			"execution_id": map[string]interface{}{
				"type": "string", "description": "执行ID",
			},
		},
		[]string{"execution_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			executionID := arguments["execution_id"].(string)
			resp, err := zentaoClient.GetExecution(executionID)
			if err != nil {
				return nil, fmt.Errorf("获取执行详情失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建执行
	addTool(s, "zentao_create_execution", "创建执行",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.CreateProjectsExecutions(projectID, &zentao.CreateProjectsExecutionsRequest{})
			if err != nil {
				return nil, fmt.Errorf("创建执行失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新执行
	addTool(s, "zentao_update_execution", "更新执行",
		map[string]interface{}{
			"execution_id": map[string]interface{}{
				"type": "string", "description": "执行ID",
			},
		},
		[]string{"execution_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			executionID := arguments["execution_id"].(string)
			resp, err := zentaoClient.UpdateExecutions(executionID, &zentao.UpdateExecutionsRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新执行失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除执行
	addTool(s, "zentao_delete_execution", "删除执行",
		map[string]interface{}{
			"execution_id": map[string]interface{}{
				"type": "string", "description": "执行ID",
			},
		},
		[]string{"execution_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			executionID := arguments["execution_id"].(string)
			resp, err := zentaoClient.DeleteExecutions(executionID)
			if err != nil {
				return nil, fmt.Errorf("删除执行失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

// ============= 测试用例管理 (5个) =============
func registerTestcaseTools(s *server.MCPServer) {
	// 获取产品测试用例列表
	addTool(s, "zentao_list_product_testcases", "获取产品测试用例列表",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.GetProductsTestcase(productID)
			if err != nil {
				return nil, fmt.Errorf("获取产品测试用例列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取测试用例详情
	addTool(s, "zentao_get_testcase", "获取测试用例详情",
		map[string]interface{}{
			"testcase_id": map[string]interface{}{
				"type": "string", "description": "测试用例ID",
			},
		},
		[]string{"testcase_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			testcaseID := arguments["testcase_id"].(string)
			resp, err := zentaoClient.GetTestcase(testcaseID)
			if err != nil {
				return nil, fmt.Errorf("获取测试用例详情失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建测试用例
	addTool(s, "zentao_create_testcase", "创建测试用例",
		map[string]interface{}{
			"product_id": map[string]interface{}{
				"type": "string", "description": "产品ID",
			},
		},
		[]string{"product_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			productID := arguments["product_id"].(string)
			resp, err := zentaoClient.CreateProductsTestcases(productID, &zentao.CreateProductsTestcasesRequest{})
			if err != nil {
				return nil, fmt.Errorf("创建测试用例失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新测试用例
	addTool(s, "zentao_update_testcase", "更新测试用例",
		map[string]interface{}{
			"testcase_id": map[string]interface{}{
				"type": "string", "description": "测试用例ID",
			},
		},
		[]string{"testcase_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			testcaseID := arguments["testcase_id"].(string)
			resp, err := zentaoClient.UpdateTestcases(testcaseID, &zentao.UpdateTestcasesRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新测试用例失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除测试用例
	addTool(s, "zentao_delete_testcase", "删除测试用例",
		map[string]interface{}{
			"testcase_id": map[string]interface{}{
				"type": "string", "description": "测试用例ID",
			},
		},
		[]string{"testcase_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			testcaseID := arguments["testcase_id"].(string)
			resp, err := zentaoClient.DeleteTestcases(testcaseID)
			if err != nil {
				return nil, fmt.Errorf("删除测试用例失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

// ============= 测试单管理 (3个) =============
func registerTesttaskTools(s *server.MCPServer) {
	// 获取测试单列表
	addTool(s, "zentao_list_testtasks", "获取测试单列表",
		map[string]interface{}{},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			resp, err := zentaoClient.ListTesttasks()
			if err != nil {
				return nil, fmt.Errorf("获取测试单列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取项目测试单列表
	addTool(s, "zentao_list_project_testtasks", "获取项目测试单列表",
		map[string]interface{}{
			"project_id": map[string]interface{}{
				"type": "string", "description": "项目ID",
			},
		},
		[]string{"project_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			projectID := arguments["project_id"].(string)
			resp, err := zentaoClient.GetProjectsTesttask(projectID)
			if err != nil {
				return nil, fmt.Errorf("获取项目测试单列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取测试单详情
	addTool(s, "zentao_get_testtask", "获取测试单详情",
		map[string]interface{}{
			"testtask_id": map[string]interface{}{
				"type": "string", "description": "测试单ID",
			},
		},
		[]string{"testtask_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			testtaskID := arguments["testtask_id"].(string)
			err := zentaoClient.GetTesttask(testtaskID)
			if err != nil {
				return nil, fmt.Errorf("获取测试单详情失败: %w", err)
			}
			return mcp.NewToolResultText("获取成功"), nil
		})
}

// ============= 反馈管理 (7个) =============
func registerFeedbackTools(s *server.MCPServer) {
	// 获取反馈列表
	addTool(s, "zentao_list_feedbacks", "获取反馈列表",
		map[string]interface{}{},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			resp, err := zentaoClient.ListFeedbacks()
			if err != nil {
				return nil, fmt.Errorf("获取反馈列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取反馈详情
	addTool(s, "zentao_get_feedback", "获取反馈详情",
		map[string]interface{}{
			"feedback_id": map[string]interface{}{
				"type": "string", "description": "反馈ID",
			},
		},
		[]string{"feedback_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			feedbackID := arguments["feedback_id"].(string)
			resp, err := zentaoClient.GetFeedback(feedbackID)
			if err != nil {
				return nil, fmt.Errorf("获取反馈详情失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建反馈
	addTool(s, "zentao_create_feedback", "创建反馈",
		map[string]interface{}{
			"product": map[string]interface{}{
				"type": "string", "description": "所属产品",
			},
			"title": map[string]interface{}{
				"type": "string", "description": "标题",
			},
			"module": map[string]interface{}{
				"type": "string", "description": "所属分类",
			},
			"type": map[string]interface{}{
				"type": "string", "description": "类型(story 需求 | task 任务 | bug Bug | todo 代办 | advice 建议)",
			},
			"desc": map[string]interface{}{
				"type": "string", "description": "描述",
			},
			"public": map[string]interface{}{
				"type": "string", "description": "公开",
			},
			"notify": map[string]interface{}{
				"type": "string", "description": "通知",
			},
			"notifyEmail": map[string]interface{}{
				"type": "string", "description": "通知邮箱",
			},
			"feedbackBy": map[string]interface{}{
				"type": "string", "description": "反馈者",
			},
		},
		[]string{"product", "title"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			req := &zentao.CreateFeedbacksRequest{}

			if product, ok := arguments["product"].(string); ok {
				if productInt, err := strconv.Atoi(product); err == nil {
					req.Product = productInt
				}
			}
			if title, ok := arguments["title"].(string); ok {
				req.Title = title
			}
			if module, ok := arguments["module"].(string); ok {
				if moduleInt, err := strconv.Atoi(module); err == nil {
					req.Module = moduleInt
				}
			}
			if typ, ok := arguments["type"].(string); ok {
				req.Type = typ
			}
			if desc, ok := arguments["desc"].(string); ok {
				req.Desc = desc
			}
			if public, ok := arguments["public"].(string); ok {
				if publicInt, err := strconv.Atoi(public); err == nil {
					req.Public = publicInt
				}
			}
			if notify, ok := arguments["notify"].(string); ok {
				if notifyInt, err := strconv.Atoi(notify); err == nil {
					req.Notify = notifyInt
				}
			}
			if notifyEmail, ok := arguments["notifyEmail"].(string); ok {
				req.Notifyemail = notifyEmail
			}
			if feedbackBy, ok := arguments["feedbackBy"].(string); ok {
				req.Feedbackby = feedbackBy
			}

			resp, err := zentaoClient.CreateFeedbacks(req)
			if err != nil {
				return nil, fmt.Errorf("创建反馈失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新反馈
	addTool(s, "zentao_update_feedback", "更新反馈",
		map[string]interface{}{
			"feedback_id": map[string]interface{}{
				"type": "string", "description": "反馈ID",
			},
		},
		[]string{"feedback_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			feedbackID := arguments["feedback_id"].(string)
			resp, err := zentaoClient.UpdateFeedbacks(feedbackID, &zentao.UpdateFeedbacksRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新反馈失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除反馈
	addTool(s, "zentao_delete_feedback", "删除反馈",
		map[string]interface{}{
			"feedback_id": map[string]interface{}{
				"type": "string", "description": "反馈ID",
			},
		},
		[]string{"feedback_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			feedbackID := arguments["feedback_id"].(string)
			resp, err := zentaoClient.DeleteFeedbacks(feedbackID)
			if err != nil {
				return nil, fmt.Errorf("删除反馈失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 指派反馈
	addTool(s, "zentao_assign_feedback", "指派反馈",
		map[string]interface{}{
			"feedback_id": map[string]interface{}{
				"type": "string", "description": "反馈ID",
			},
		},
		[]string{"feedback_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			feedbackID := arguments["feedback_id"].(string)
			resp, err := zentaoClient.CreateFeedbacksAssign(feedbackID, &zentao.CreateFeedbacksAssignRequest{})
			if err != nil {
				return nil, fmt.Errorf("指派反馈失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 关闭反馈
	addTool(s, "zentao_close_feedback", "关闭反馈",
		map[string]interface{}{
			"feedback_id": map[string]interface{}{
				"type": "string", "description": "反馈ID",
			},
		},
		[]string{"feedback_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			feedbackID := arguments["feedback_id"].(string)
			resp, err := zentaoClient.CreateFeedbacksClose(feedbackID, &zentao.CreateFeedbacksCloseRequest{})
			if err != nil {
				return nil, fmt.Errorf("关闭反馈失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}

// ============= 工单管理 (5个) =============
func registerTicketTools(s *server.MCPServer) {
	// 获取工单列表
	addTool(s, "zentao_list_tickets", "获取工单列表",
		map[string]interface{}{},
		[]string{},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			resp, err := zentaoClient.ListTickets()
			if err != nil {
				return nil, fmt.Errorf("获取工单列表失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 获取工单详情
	addTool(s, "zentao_get_ticket", "获取工单详情",
		map[string]interface{}{
			"ticket_id": map[string]interface{}{
				"type": "string", "description": "工单ID",
			},
		},
		[]string{"ticket_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			ticketID := arguments["ticket_id"].(string)
			resp, err := zentaoClient.GetTicket(ticketID)
			if err != nil {
				return nil, fmt.Errorf("获取工单详情失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 创建工单
	addTool(s, "zentao_create_ticket", "创建工单",
		map[string]interface{}{
			"product": map[string]interface{}{
				"type": "string", "description": "所属产品ID",
			},
			"module": map[string]interface{}{
				"type": "string", "description": "所属模块ID",
			},
			"title": map[string]interface{}{
				"type": "string", "description": "工单名称",
			},
			"type": map[string]interface{}{
				"type": "string", "description": "工单类型(code 程序报错 | data 数据错误 | stuck 流程卡断 | security 安全问题 | affair 事务)",
			},
		},
		[]string{"product", "module", "title"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			req := &zentao.CreateTicketsRequest{}

			if product, ok := arguments["product"].(string); ok {
				if productInt, err := strconv.Atoi(product); err == nil {
					req.Product = productInt
				}
			}
			if module, ok := arguments["module"].(string); ok {
				if moduleInt, err := strconv.Atoi(module); err == nil {
					req.Module = moduleInt
				}
			}
			if title, ok := arguments["title"].(string); ok {
				req.Title = title
			}
			if typ, ok := arguments["type"].(string); ok {
				req.Type = typ
			}

			resp, err := zentaoClient.CreateTickets(req)
			if err != nil {
				return nil, fmt.Errorf("创建工单失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 更新工单
	addTool(s, "zentao_update_ticket", "更新工单",
		map[string]interface{}{
			"ticket_id": map[string]interface{}{
				"type": "string", "description": "工单ID",
			},
		},
		[]string{"ticket_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			ticketID := arguments["ticket_id"].(string)
			resp, err := zentaoClient.UpdateTickets(ticketID, &zentao.UpdateTicketsRequest{})
			if err != nil {
				return nil, fmt.Errorf("更新工单失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})

	// 删除工单
	addTool(s, "zentao_delete_ticket", "删除工单",
		map[string]interface{}{
			"ticket_id": map[string]interface{}{
				"type": "string", "description": "工单ID",
			},
		},
		[]string{"ticket_id"},
		func(arguments map[string]interface{}) (*mcp.CallToolResult, error) {
			ticketID := arguments["ticket_id"].(string)
			resp, err := zentaoClient.DeleteTickets(ticketID)
			if err != nil {
				return nil, fmt.Errorf("删除工单失败: %w", err)
			}
			data, _ := json.MarshalIndent(resp, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		})
}
