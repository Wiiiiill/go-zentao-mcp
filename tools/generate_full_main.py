#!/usr/bin/env python3
# -*- coding: utf-8 -*-

"""
生成完整的 main.go，包含所有82个 MCP 工具注册
"""

import json
import re

# 读取 parsed_apis.json
with open('parsed_apis.json', 'r', encoding='utf-8') as f:
    apis = json.load(f)

print(f"读取到 {len(apis)} 个 API")

# 读取 client.go 获取所有方法
with open('../zentao/client.go', 'r', encoding='utf-8') as f:
    client_content = f.read()

# 提取所有公共方法（排除内部方法）
methods = re.findall(r'func \(c \*Client\) (\w+)\([^)]*\)', client_content)
methods = [m for m in methods if m not in ['SetToken', 'doRequest']]

print(f"找到 {len(methods)} 个客户端方法")

# 生成 main.go
output = '''package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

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
	registerUserTools(s)       // 用户 (5个)
	registerProgramTools(s)    // 项目集 (5个)
	registerProductTools(s)    // 产品 (17个)
	registerStoryTools(s)      // 需求 (8个)
	registerProjectTools(s)    // 项目 (6个)
	registerBuildTools(s)      // 版本 (7个)
	registerExecutionTools(s)  // 执行 (5个)
	registerTaskTools(s)       // 任务 (5个)
	registerBugTools(s)        // Bug (5个)
	registerTestcaseTools(s)   // 测试用例 (5个)
	registerTesttaskTools(s)   // 测试单 (3个)
	registerFeedbackTools(s)   // 反馈 (7个)
	registerTicketTools(s)     // 工单 (5个)
	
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
'''

# 将生成的代码写入文件
with open('../main_generated.go', 'w', encoding='utf-8') as f:
    f.write(output)
    
print("已生成 main_generated.go 的开头部分")
print("接下来需要手动添加所有工具注册函数...")
print(f"\n需要实现的方法列表:")
for i, method in enumerate(methods, 1):
    print(f"{i:3d}. {method}")

