#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
检查 parsed_apis.json 中的 API 参数与 Go 代码中的实现是否一致
"""

import json
import re
import sys
from pathlib import Path

# 读取 parsed_apis.json
with open('tools/parsed_apis.json', 'r', encoding='utf-8') as f:
    apis = json.load(f)

# 读取 main.go 获取 MCP 注册的参数
with open('main.go', 'r', encoding='utf-8') as f:
    main_content = f.read()

# 读取 zentao/client.go 获取 API 调用方法的参数
with open('zentao/client.go', 'r', encoding='utf-8') as f:
    client_content = f.read()

# 读取 zentao/types.go 获取请求结构体定义
with open('zentao/types.go', 'r', encoding='utf-8') as f:
    types_content = f.read()

print(f"读取到 {len(apis)} 个 API 定义\n")

# 映射 API title 到 MCP 工具名称
title_to_tool = {
    "获取Token": "zentao_login",
    "设置Token": "zentao_set_token",
    "获取用户信息": "zentao_get_user",
    "获取用户列表": "zentao_list_users",
    "创建用户": "zentao_create_user",
    "修改用户信息": "zentao_update_user",
    "删除用户": "zentao_delete_user",
    "获取项目集列表": "zentao_list_programs",
    "获取项目集详情": "zentao_get_program",
    "创建项目集": "zentao_create_program",
    "修改项目集": "zentao_update_program",
    "删除项目集": "zentao_delete_program",
    "获取产品列表": "zentao_list_products",
    "获取产品详情": "zentao_get_product",
    "创建产品": "zentao_create_product",
    "编辑产品": "zentao_update_product",
    "删除产品": "zentao_delete_product",
    "获取产品发布列表": "zentao_list_product_releases",
    "创建计划": "zentao_create_product_plan",
    "获取产品计划列表": "zentao_list_product_plans",
    "获取计划详情": "zentao_get_product_plan",
    "修改计划": "zentao_update_product_plan",
    "删除计划": "zentao_delete_product_plan",
    "产品计划关联需求": "zentao_link_plan_stories",
    "产品计划取消关联需求": "zentao_unlink_plan_stories",
    "产品计划关联Bug": "zentao_link_plan_bugs",
    "产品计划取消关联Bug": "zentao_unlink_plan_bugs",
    "获取项目列表": "zentao_list_projects",
    "获取项目详情": "zentao_get_project",
    "创建项目": "zentao_create_project",
    "修改项目": "zentao_update_project",
    "删除项目": "zentao_delete_project",
    "获取项目发布列表": "zentao_list_project_releases",
    "获取需求详情": "zentao_get_story",
    "获取产品的需求列表": "zentao_list_product_stories",
    "创建需求": "zentao_create_story",
    "更新需求": "zentao_update_story",
    "修改需求其他字段": "zentao_update_story",
    "删除需求": "zentao_delete_story",
    "变更需求": "zentao_change_story",
    "获取项目需求列表": "zentao_list_project_stories",
    "获取执行需求列表": "zentao_list_execution_stories",
    "获取任务详细信息": "zentao_get_task",
    "获取执行的任务列表": "zentao_list_execution_tasks",
    "创建任务": "zentao_create_task",
    "更新任务": "zentao_update_task",
    "删除任务": "zentao_delete_task",
    "获取Bug详细信息": "zentao_get_bug",
    "获取产品的Bug列表": "zentao_list_product_bugs",
    "创建Bug": "zentao_create_bug",
    "更新Bug": "zentao_update_bug",
    "删除Bug": "zentao_delete_bug",
    "获取项目版本列表": "zentao_list_project_builds",
    "获取执行版本列表": "zentao_list_execution_builds",
    "获取版本详情": "zentao_get_build",
    "创建版本": "zentao_create_build",
    "更新版本": "zentao_update_build",
    "删除版本": "zentao_delete_build",
    "获取项目的执行列表": "zentao_list_project_executions",
    "获取执行详情": "zentao_get_execution",
    "创建执行": "zentao_create_execution",
    "更新执行": "zentao_update_execution",
    "删除执行": "zentao_delete_execution",
    "获取产品测试用例列表": "zentao_list_product_testcases",
    "获取测试用例详情": "zentao_get_testcase",
    "创建测试用例": "zentao_create_testcase",
    "更新测试用例": "zentao_update_testcase",
    "删除测试用例": "zentao_delete_testcase",
    "获取测试单列表": "zentao_list_testtasks",
    "获取项目测试单列表": "zentao_list_project_testtasks",
    "获取测试单详情": "zentao_get_testtask",
    "获取反馈列表": "zentao_list_feedbacks",
    "获取反馈详情": "zentao_get_feedback",
    "创建反馈": "zentao_create_feedback",
    "更新反馈": "zentao_update_feedback",
    "删除反馈": "zentao_delete_feedback",
    "指派反馈": "zentao_assign_feedback",
    "关闭反馈": "zentao_close_feedback",
    "获取工单列表": "zentao_list_tickets",
    "获取工单详情": "zentao_get_ticket",
    "创建工单": "zentao_create_ticket",
    "更新工单": "zentao_update_ticket",
    "删除工单": "zentao_delete_ticket",
}

# 从 main.go 中提取 MCP 工具的参数定义
def extract_mcp_params(tool_name):
    """从 main.go 中提取 MCP 工具的参数"""
    pattern = rf'addTool\(s, "{re.escape(tool_name)}"[^,]+,\s*map\[string\]interface\{{(?P<props>.*?)\}}\s*,\s*\[(?P<required>.*?)\]\s*,'
    match = re.search(pattern, main_content, re.DOTALL)
    if not match:
        return None, None
    
    props_str = match.group('props')
    required_str = match.group('required')
    
    # 解析 props
    props = {}
    prop_pattern = r'"([^"]+)":\s*map\[string\]interface\{{[^}]*"type":\s*"([^"]+)"[^}]*"description":\s*"([^"]+)"'
    for prop_match in re.finditer(prop_pattern, props_str):
        prop_name = prop_match.group(1)
        prop_type = prop_match.group(2)
        prop_desc = prop_match.group(3)
        props[prop_name] = {'type': prop_type, 'description': prop_desc}
    
    # 解析 required
    required = []
    required_pattern = r'"([^"]+)"'
    for req_match in re.finditer(required_pattern, required_str):
        required.append(req_match.group(1))
    
    return props, required

# 从 types.go 中提取请求结构体的字段
def extract_request_struct_fields(struct_name):
    """从 types.go 中提取请求结构体的字段"""
    pattern = rf'type\s+{re.escape(struct_name)}\s+struct\s+{{(?P<fields>.*?)}}'
    match = re.search(pattern, types_content, re.DOTALL)
    if not match:
        return {}
    
    fields_str = match.group('fields')
    fields = {}
    
    # 匹配字段定义，格式如: FieldName string `json:"field_name"`
    field_pattern = r'(\w+)\s+(\w+)\s+`json:"([^"]+)"[^`]*`'
    for field_match in re.finditer(field_pattern, fields_str):
        go_name = field_match.group(1)
        go_type = field_match.group(2)
        json_name = field_match.group(3)
        fields[json_name] = {'go_name': go_name, 'go_type': go_type}
    
    return fields

# 检查每个 API
issues = []
checked_count = 0

for api in apis:
    title = api.get('title', '')
    if not title or title not in title_to_tool:
        continue
    
    tool_name = title_to_tool[title]
    checked_count += 1
    
    # 获取 JSON 中定义的参数
    json_params = {}
    json_required = []
    
    # 从 request_body 中获取参数
    for param in api.get('request_body', []):
        param_name = param.get('name', '')
        param_type = param.get('type', 'string')
        param_required = param.get('required', '否') == '是'
        json_params[param_name] = {
            'type': param_type,
            'required': param_required,
            'description': param.get('description', '')
        }
        if param_required:
            json_required.append(param_name)
    
    # 从 params 中获取 URL 参数（这些通常是路径参数或查询参数）
    for param in api.get('params', []):
        param_name = param.get('name', '')
        param_type = param.get('type', 'string')
        param_required = param.get('required', '否') == '是'
        json_params[param_name] = {
            'type': param_type,
            'required': param_required,
            'description': param.get('description', ''),
            'in': 'path'  # 通常是路径参数
        }
        if param_required:
            json_required.append(param_name)
    
    # 获取 MCP 注册的参数
    mcp_props, mcp_required = extract_mcp_params(tool_name)
    
    if mcp_props is None:
        issues.append({
            'api': title,
            'tool': tool_name,
            'issue': 'MCP 工具未找到',
            'json_params': list(json_params.keys()),
            'mcp_params': []
        })
        continue
    
    # 比较参数
    json_param_names = set(json_params.keys())
    mcp_param_names = set(mcp_props.keys())
    
    # 检查缺失的参数
    missing_in_mcp = json_param_names - mcp_param_names
    extra_in_mcp = mcp_param_names - json_param_names
    
    # 检查必填参数
    json_required_set = set(json_required)
    mcp_required_set = set(mcp_required)
    missing_required = json_required_set - mcp_required_set
    extra_required = mcp_required_set - json_required_set
    
    if missing_in_mcp or extra_in_mcp or missing_required or extra_required:
        issues.append({
            'api': title,
            'tool': tool_name,
            'json_params': json_param_names,
            'mcp_params': mcp_param_names,
            'missing_in_mcp': missing_in_mcp,
            'extra_in_mcp': extra_in_mcp,
            'json_required': json_required_set,
            'mcp_required': mcp_required_set,
            'missing_required': missing_required,
            'extra_required': extra_required
        })

print(f"检查了 {checked_count} 个 API\n")

if issues:
    print(f"发现 {len(issues)} 个不一致的问题：\n")
    for issue in issues:
        print(f"API: {issue['api']} ({issue['tool']})")
        if 'issue' in issue:
            print(f"  问题: {issue['issue']}")
        else:
            if issue['missing_in_mcp']:
                print(f"  ❌ MCP 中缺失的参数: {issue['missing_in_mcp']}")
            if issue['extra_in_mcp']:
                print(f"  ⚠️  MCP 中多余的参数: {issue['extra_in_mcp']}")
            if issue['missing_required']:
                print(f"  ❌ MCP 中缺失的必填参数: {issue['missing_required']}")
            if issue['extra_required']:
                print(f"  ⚠️  MCP 中多余的必填参数: {issue['extra_required']}")
        print()
    
    sys.exit(1)
else:
    print("✓ 所有 API 参数都一致！")
    sys.exit(0)

