#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
简单检查 API 参数一致性
"""

import json
import re

# 读取 parsed_apis.json
print("读取 parsed_apis.json...")
with open('tools/parsed_apis.json', 'r', encoding='utf-8') as f:
    apis = json.load(f)

# 读取 main.go
print("读取 main.go...")
with open('main.go', 'r', encoding='utf-8') as f:
    main_content = f.read()

print(f"找到 {len(apis)} 个 API\n")

# 检查几个关键 API
test_apis = [
    ("获取Token", "zentao_login"),
    ("获取用户信息", "zentao_get_user"),
    ("创建用户", "zentao_create_user"),
    ("获取用户列表", "zentao_list_users"),
]

for api_title, tool_name in test_apis:
    print(f"\n检查: {api_title} ({tool_name})")
    
    # 找到对应的 API
    api = None
    for a in apis:
        if a.get('title') == api_title:
            api = a
            break
    
    if not api:
        print(f"  [ERROR] 未找到 API: {api_title}")
        continue
    
    # 提取 JSON 中的参数
    json_params = {}
    json_required = []
    
    # 从 request_body 获取
    for param in api.get('request_body', []):
        name = param.get('name', '')
        required = param.get('required', '否') == '是'
        json_params[name] = param
        if required:
            json_required.append(name)
    
    # 从 path 中提取路径参数（如 /users/:id）
    path = api.get('path', '')
    path_params = re.findall(r':(\w+)', path)
    for param_name in path_params:
        json_params[param_name] = {'name': param_name, 'type': 'string', 'in': 'path'}
        json_required.append(param_name)
    
    # 从 params 获取查询参数
    for param in api.get('params', []):
        name = param.get('name', '')
        required = param.get('required', '否') == '是'
        json_params[name] = param
        if required:
            json_required.append(name)
    
    print(f"  JSON 参数: {list(json_params.keys())}")
    print(f"  JSON 必填: {json_required}")
    
    # 从 main.go 中提取 MCP 参数
    # 匹配格式: addTool(s, "tool_name", "desc",\n    map[string]interface{}{...},\n    []string{...},
    # 先找到工具定义的位置
    tool_pos = main_content.find(f'addTool(s, "{tool_name}"')
    if tool_pos == -1:
        print(f"  [ERROR] 未找到 MCP 工具: {tool_name}")
        continue
    
    # 从该位置开始提取
    tool_section = main_content[tool_pos:tool_pos+2000]  # 取足够长的片段
    
    # 提取 props
    props_match = re.search(r'map\[string\]interface\{\{(.*?)\}\}', tool_section, re.DOTALL)
    if not props_match:
        print(f"  [ERROR] 无法解析 props: {tool_name}")
        continue
    
    props_str = props_match.group(1)
    
    # 提取 required
    required_match = re.search(r'\[\]string\{(.*?)\}', tool_section, re.DOTALL)
    if not required_match:
        print(f"  [ERROR] 无法解析 required: {tool_name}")
        continue
    
    required_str = required_match.group(1)
    
    match = True  # 标记为已找到
    
    # 解析 props
    mcp_params = {}
    prop_pattern = r'"([^"]+)":\s*map\[string\]interface\{{[^}]*"type":\s*"([^"]+)"[^}]*"description":\s*"([^"]+)"'
    for m in re.finditer(prop_pattern, props_str):
        mcp_params[m.group(1)] = {'type': m.group(2), 'description': m.group(3)}
    
    # 解析 required
    mcp_required = re.findall(r'"([^"]+)"', required_str)
    
    print(f"  MCP 参数: {list(mcp_params.keys())}")
    print(f"  MCP 必填: {mcp_required}")
    
    # 比较
    json_keys = set(json_params.keys())
    mcp_keys = set(mcp_params.keys())
    
    # 处理路径参数名称映射（如 id -> user_id）
    path_param_mapping = {
        'id': 'user_id',
        'product_id': 'product_id',
        'project_id': 'project_id',
        'story_id': 'story_id',
        'task_id': 'task_id',
        'bug_id': 'bug_id',
        'execution_id': 'execution_id',
        'build_id': 'build_id',
        'plan_id': 'plan_id',
        'testcase_id': 'testcase_id',
        'testtask_id': 'testtask_id',
        'feedback_id': 'feedback_id',
        'ticket_id': 'ticket_id',
        'program_id': 'program_id',
    }
    
    # 映射 JSON 参数名到 MCP 参数名
    mapped_json_keys = set()
    for key in json_keys:
        mapped_key = path_param_mapping.get(key, key)
        mapped_json_keys.add(mapped_key)
    
    missing = mapped_json_keys - mcp_keys
    extra = mcp_keys - mapped_json_keys
    
    if missing:
        print(f"  [ERROR] MCP 缺失: {missing}")
    if extra:
        print(f"  [WARN] MCP 多余: {extra}")
    if not missing and not extra:
        print(f"  [OK] 参数名称一致")
    
    # 检查必填参数
    mapped_json_required = [path_param_mapping.get(r, r) for r in json_required]
    missing_req = set(mapped_json_required) - set(mcp_required)
    extra_req = set(mcp_required) - set(mapped_json_required)
    
    if missing_req:
        print(f"  [ERROR] MCP 缺失必填: {missing_req}")
    if extra_req:
        print(f"  [WARN] MCP 多余必填: {extra_req}")
    if not missing_req and not extra_req:
        print(f"  [OK] 必填参数一致")

print("\n\n检查完成！")

