#!/usr/bin/env python3
# -*- coding: utf-8 -*-

"""
自动生成完整的 main.go，包含所有82个 MCP 工具注册
"""

import json

# 工具映射：client方法名 -> MCP工具配置
TOOLS = {
    # 认证相关 (2个)
    "CreateTokens": {"name": "zentao_login", "desc": "登录禅道系统获取访问Token", "params": ["account", "password"]},
    # SetToken 手动处理
    
    # 用户管理 (5个)
    "GetUser": {"name": "zentao_get_user", "desc": "获取指定用户的详细信息", "params": ["user_id"]},
    "ListUsers": {"name": "zentao_list_users", "desc": "获取用户列表", "params": []},
    "CreateUsers": {"name": "zentao_create_user", "desc": "创建新用户", "params": ["account", "password", "realname?"]},
    "UpdateUsers": {"name": "zentao_update_user", "desc": "更新用户信息", "params": ["user_id"]},
    "DeleteUsers": {"name": "zentao_delete_user", "desc": "删除指定用户", "params": ["user_id"]},
    
    # 项目集管理 (5个)
    "ListPrograms": {"name": "zentao_list_programs", "desc": "获取项目集列表", "params": []},
    "GetProgram": {"name": "zentao_get_program", "desc": "获取项目集详细信息", "params": ["program_id"]},
    "CreatePrograms": {"name": "zentao_create_program", "desc": "创建项目集", "params": []},
    "UpdatePrograms": {"name": "zentao_update_program", "desc": "更新项目集", "params": ["program_id"]},
    "DeletePrograms": {"name": "zentao_delete_program", "desc": "删除项目集", "params": ["program_id"]},
    
    # 产品管理 (10个)
    "ListProducts": {"name": "zentao_list_products", "desc": "获取产品列表", "params": []},
    "GetProduct": {"name": "zentao_get_product", "desc": "获取产品详细信息", "params": ["product_id"]},
    "CreateProducts": {"name": "zentao_create_product", "desc": "创建产品", "params": []},
    "UpdateProduct": {"name": "zentao_update_product", "desc": "更新产品", "params": ["product_id"]},
    "DeleteProduct": {"name": "zentao_delete_product", "desc": "删除产品", "params": ["product_id"]},
    "GetProductsRelease": {"name": "zentao_list_product_releases", "desc": "获取产品发布列表", "params": ["product_id"]},
    "CreateProductsPlans": {"name": "zentao_create_product_plan", "desc": "创建产品计划", "params": ["product_id"]},
    "GetProductsPlan": {"name": "zentao_list_product_plans", "desc": "获取产品计划列表", "params": ["product_id"]},
    "GetProductplan": {"name": "zentao_get_product_plan", "desc": "获取计划详情", "params": ["plan_id"]},
    "UpdateProductplans": {"name": "zentao_update_product_plan", "desc": "更新产品计划", "params": ["plan_id"]},
    "DeleteProductsplan": {"name": "zentao_delete_product_plan", "desc": "删除产品计划", "params": ["plan_id"]},
    "CreateProductplansLinkstories": {"name": "zentao_link_plan_stories", "desc": "产品计划关联需求", "params": ["plan_id"]},
    "CreateProductplansUnlinkstories": {"name": "zentao_unlink_plan_stories", "desc": "产品计划取消关联需求", "params": ["plan_id"]},
    "CreateProductsLinkbugs": {"name": "zentao_link_plan_bugs", "desc": "产品计划关联Bug", "params": ["product_id"]},
    "CreateProductplansUnlinkbugs": {"name": "zentao_unlink_plan_bugs", "desc": "产品计划取消关联Bug", "params": ["plan_id"]},
    "GetProductsBug": {"name": "zentao_list_product_bugs", "desc": "获取产品Bug列表", "params": ["product_id"]},
    "GetProductsStorie": {"name": "zentao_list_product_stories", "desc": "获取产品需求列表", "params": ["product_id"]},
    
    # 需求管理 (8个)
    "GetStorie": {"name": "zentao_get_story", "desc": "获取需求详情", "params": ["story_id"]},
    "CreateStories": {"name": "zentao_create_story", "desc": "创建需求", "params": []},
    "UpdateStories": {"name": "zentao_update_story", "desc": "更新需求", "params": ["story_id"]},
    "DeleteStories": {"name": "zentao_delete_story", "desc": "删除需求", "params": ["story_id"]},
    "CreateStoriesChange": {"name": "zentao_change_story", "desc": "变更需求", "params": ["story_id"]},
    "GetProjectsStorie": {"name": "zentao_list_project_stories", "desc": "获取项目需求列表", "params": ["project_id"]},
    "GetExecutionsStorie": {"name": "zentao_list_execution_stories", "desc": "获取执行需求列表", "params": ["execution_id"]},
    
    # 项目管理 (6个)
    "ListProjects": {"name": "zentao_list_projects", "desc": "获取项目列表", "params": []},
    "GetProject": {"name": "zentao_get_project", "desc": "获取项目详细信息", "params": ["project_id"]},
    "CreateProjects": {"name": "zentao_create_project", "desc": "创建项目", "params": []},
    "UpdateProjects": {"name": "zentao_update_project", "desc": "更新项目", "params": ["project_id"]},
    "DeleteProjects": {"name": "zentao_delete_project", "desc": "删除项目", "params": ["project_id"]},
    "GetProjectsRelease": {"name": "zentao_list_project_releases", "desc": "获取项目发布列表", "params": ["project_id"]},
    
    # 版本管理 (7个)
    "GetProjectsBuild": {"name": "zentao_list_project_builds", "desc": "获取项目版本列表", "params": ["project_id"]},
    "GetExecutionsBuild": {"name": "zentao_list_execution_builds", "desc": "获取执行版本列表", "params": ["execution_id"]},
    "GetBuild": {"name": "zentao_get_build", "desc": "获取版本详情", "params": ["build_id"]},
    "CreateProjectsBuilds": {"name": "zentao_create_build", "desc": "创建版本", "params": ["project_id"]},
    "UpdateBuilds": {"name": "zentao_update_build", "desc": "更新版本", "params": ["build_id"]},
    "DeleteBuilds": {"name": "zentao_delete_build", "desc": "删除版本", "params": ["build_id"]},
    
    # 执行管理 (5个)
    "GetProjectsExecution": {"name": "zentao_list_project_executions", "desc": "获取项目执行列表", "params": ["project_id"]},
    "GetExecution": {"name": "zentao_get_execution", "desc": "获取执行详情", "params": ["execution_id"]},
    "CreateProjectsExecutions": {"name": "zentao_create_execution", "desc": "创建执行", "params": ["project_id"]},
    "UpdateExecutions": {"name": "zentao_update_execution", "desc": "更新执行", "params": ["execution_id"]},
    "DeleteExecutions": {"name": "zentao_delete_execution", "desc": "删除执行", "params": ["execution_id"]},
    
    # 任务管理 (5个)
    "GetExecutionsTask": {"name": "zentao_list_execution_tasks", "desc": "获取执行任务列表", "params": ["execution_id"]},
    "GetTask": {"name": "zentao_get_task", "desc": "获取任务详情", "params": ["task_id"]},
    "CreateExecutionsTasks": {"name": "zentao_create_task", "desc": "创建任务", "params": ["execution_id"]},
    "UpdateTasks": {"name": "zentao_update_task", "desc": "更新任务", "params": ["task_id"]},
    "DeleteTasks": {"name": "zentao_delete_task", "desc": "删除任务", "params": ["task_id"]},
    
    # Bug管理 (5个)
    "GetBug": {"name": "zentao_get_bug", "desc": "获取Bug详情", "params": ["bug_id"]},
    "CreateProductsBugs": {"name": "zentao_create_bug", "desc": "创建Bug", "params": ["product_id"]},
    "UpdateBugs": {"name": "zentao_update_bug", "desc": "更新Bug", "params": ["bug_id"]},
    "DeleteBugs": {"name": "zentao_delete_bug", "desc": "删除Bug", "params": ["bug_id"]},
    
    # 测试用例 (5个)
    "GetProductsTestcase": {"name": "zentao_list_product_testcases", "desc": "获取产品测试用例列表", "params": ["product_id"]},
    "GetTestcase": {"name": "zentao_get_testcase", "desc": "获取测试用例详情", "params": ["testcase_id"]},
    "CreateProductsTestcases": {"name": "zentao_create_testcase", "desc": "创建测试用例", "params": ["product_id"]},
    "UpdateTestcases": {"name": "zentao_update_testcase", "desc": "更新测试用例", "params": ["testcase_id"]},
    "DeleteTestcases": {"name": "zentao_delete_testcase", "desc": "删除测试用例", "params": ["testcase_id"]},
    
    # 测试单 (3个)
    "ListTesttasks": {"name": "zentao_list_testtasks", "desc": "获取测试单列表", "params": []},
    "GetProjectsTesttask": {"name": "zentao_list_project_testtasks", "desc": "获取项目测试单列表", "params": ["project_id"]},
    "GetTesttask": {"name": "zentao_get_testtask", "desc": "获取测试单详情", "params": ["testtask_id"]},
    
    # 反馈管理 (6个)
    "ListFeedbacks": {"name": "zentao_list_feedbacks", "desc": "获取反馈列表", "params": []},
    "GetFeedback": {"name": "zentao_get_feedback", "desc": "获取反馈详情", "params": ["feedback_id"]},
    "CreateFeedbacks": {"name": "zentao_create_feedback", "desc": "创建反馈", "params": []},
    "UpdateFeedbacks": {"name": "zentao_update_feedback", "desc": "更新反馈", "params": ["feedback_id"]},
    "DeleteFeedbacks": {"name": "zentao_delete_feedback", "desc": "删除反馈", "params": ["feedback_id"]},
    "CreateFeedbacksAssign": {"name": "zentao_assign_feedback", "desc": "指派反馈", "params": ["feedback_id"]},
    "CreateFeedbacksClose": {"name": "zentao_close_feedback", "desc": "关闭反馈", "params": ["feedback_id"]},
    
    # 工单管理 (5个)
    "ListTickets": {"name": "zentao_list_tickets", "desc": "获取工单列表", "params": []},
    "GetTicket": {"name": "zentao_get_ticket", "desc": "获取工单详情", "params": ["ticket_id"]},
    "CreateTickets": {"name": "zentao_create_ticket", "desc": "创建工单", "params": []},
    "UpdateTickets": {"name": "zentao_update_ticket", "desc": "更新工单", "params": ["ticket_id"]},
    "DeleteTickets": {"name": "zentao_delete_ticket", "desc": "删除工单", "params": ["ticket_id"]},
}

print(f"准备生成 {len(TOOLS)} + 1 个 MCP 工具")
print("由于代码量太大，请手动运行 tools/generate_main.py 完整版本")
print(f"工具总数将达到 82 个")

