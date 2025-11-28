# 禅道 MCP 工具完整列表

## 总计: 82 个 MCP 工具

### 1. 认证相关 (2个)
1. `zentao_login` - 登录禅道系统获取访问Token
2. `zentao_set_token` - 设置禅道访问Token

### 2. 用户管理 (5个)
3. `zentao_get_user` - 获取指定用户的详细信息
4. `zentao_list_users` - 获取用户列表
5. `zentao_create_user` - 创建新用户
6. `zentao_update_user` - 更新用户信息
7. `zentao_delete_user` - 删除指定用户

### 3. 项目集管理 (5个)
8. `zentao_list_programs` - 获取项目集列表
9. `zentao_get_program` - 获取项目集详细信息
10. `zentao_create_program` - 创建项目集
11. `zentao_update_program` - 更新项目集
12. `zentao_delete_program` - 删除项目集

### 4. 产品管理 (17个)
13. `zentao_list_products` - 获取产品列表
14. `zentao_get_product` - 获取产品详细信息
15. `zentao_create_product` - 创建产品
16. `zentao_update_product` - 更新产品
17. `zentao_delete_product` - 删除产品
18. `zentao_list_product_releases` - 获取产品发布列表
19. `zentao_create_product_plan` - 创建产品计划
20. `zentao_list_product_plans` - 获取产品计划列表
21. `zentao_get_product_plan` - 获取计划详情
22. `zentao_update_product_plan` - 更新产品计划
23. `zentao_delete_product_plan` - 删除产品计划
24. `zentao_link_plan_stories` - 产品计划关联需求
25. `zentao_unlink_plan_stories` - 产品计划取消关联需求
26. `zentao_link_plan_bugs` - 产品计划关联Bug
27. `zentao_unlink_plan_bugs` - 产品计划取消关联Bug
28. `zentao_list_product_stories` - 获取产品的需求列表
29. `zentao_list_product_bugs` - 获取产品的Bug列表

### 5. 需求管理 (8个)
30. `zentao_get_story` - 获取需求详细信息
31. `zentao_list_product_stories` - 获取产品需求列表
32. `zentao_create_story` - 创建需求
33. `zentao_update_story` - 更新需求
34. `zentao_delete_story` - 删除需求
35. `zentao_change_story` - 变更需求
36. `zentao_list_project_stories` - 获取项目需求列表
37. `zentao_list_execution_stories` - 获取执行需求列表

### 6. 项目管理 (6个)
38. `zentao_list_projects` - 获取项目列表
39. `zentao_get_project` - 获取项目详细信息
40. `zentao_create_project` - 创建项目
41. `zentao_update_project` - 更新项目
42. `zentao_delete_project` - 删除项目
43. `zentao_list_project_releases` - 获取项目发布列表

### 7. 版本管理 (7个)
44. `zentao_list_project_builds` - 获取项目版本列表
45. `zentao_list_execution_builds` - 获取执行版本列表
46. `zentao_get_build` - 获取版本详情
47. `zentao_create_build` - 创建版本
48. `zentao_update_build` - 更新版本
49. `zentao_delete_build` - 删除版本

### 8. 执行管理 (5个)
50. `zentao_list_project_executions` - 获取项目执行列表
51. `zentao_get_execution` - 获取执行详情
52. `zentao_create_execution` - 创建执行
53. `zentao_update_execution` - 更新执行
54. `zentao_delete_execution` - 删除执行

### 9. 任务管理 (5个)
55. `zentao_get_task` - 获取任务详细信息
56. `zentao_list_execution_tasks` - 获取执行的任务列表
57. `zentao_create_task` - 创建任务
58. `zentao_update_task` - 更新任务
59. `zentao_delete_task` - 删除任务

### 10. Bug管理 (5个)
60. `zentao_get_bug` - 获取Bug详细信息
61. `zentao_list_product_bugs` - 获取产品的Bug列表
62. `zentao_create_bug` - 创建Bug
63. `zentao_update_bug` - 更新Bug
64. `zentao_delete_bug` - 删除Bug

### 11. 测试用例管理 (5个)
65. `zentao_list_product_testcases` - 获取产品测试用例列表
66. `zentao_get_testcase` - 获取测试用例详情
67. `zentao_create_testcase` - 创建测试用例
68. `zentao_update_testcase` - 更新测试用例
69. `zentao_delete_testcase` - 删除测试用例

### 12. 测试单管理 (3个)
70. `zentao_list_testtasks` - 获取测试单列表
71. `zentao_list_project_testtasks` - 获取项目测试单列表
72. `zentao_get_testtask` - 获取测试单详情

### 13. 反馈管理 (7个)
73. `zentao_list_feedbacks` - 获取反馈列表
74. `zentao_get_feedback` - 获取反馈详情
75. `zentao_create_feedback` - 创建反馈
76. `zentao_update_feedback` - 更新反馈
77. `zentao_delete_feedback` - 删除反馈
78. `zentao_assign_feedback` - 指派反馈
79. `zentao_close_feedback` - 关闭反馈

### 14. 工单管理 (5个)
80. `zentao_list_tickets` - 获取工单列表
81. `zentao_get_ticket` - 获取工单详情
82. `zentao_create_ticket` - 创建工单
83. `zentao_update_ticket` - 更新工单
84. `zentao_delete_ticket` - 删除工单

---

## 功能分类

### 查询类 (List/Get) - 44个
所有以 `list_` 或 `get_` 开头的工具

### 创建类 (Create) - 14个
所有以 `create_` 开头的工具

### 更新类 (Update) - 11个
所有以 `update_` 开头的工具

### 删除类 (Delete) - 10个
所有以 `delete_` 开头的工具

### 其他操作 - 5个
- 登录/设置Token
- 变更需求
- 关联/取消关联
- 指派/关闭

---

## 使用示例

```bash
# 启动服务器
scripts\start.bat

# 测试工具
scripts\debug.bat

# 查看所有工具
# 工具会在 MCP Inspector 中列出
```

