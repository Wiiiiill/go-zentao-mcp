#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
从解析后的 API 信息生成 Go 代码
"""

import json
import re
from typing import List, Dict, Any, Set
from collections import defaultdict


class GoCodeGenerator:
    """Go 代码生成器"""
    
    def __init__(self, apis: List[Dict[str, Any]]):
        self.apis = apis
        self.type_mapping = {
            'string': 'string',
            'int': 'int',
            'integer': 'int',
            'boolean': 'bool',
            'bool': 'bool',
            'float': 'float64',
            'double': 'float64',
            'date': 'string',
            'datetime': 'string',
            'array': '[]interface{}',
            'object': 'map[string]interface{}',
            'user': 'User',
        }
        self.structs = {}  # 存储生成的结构体
        
    def to_go_type(self, api_type: str) -> str:
        """转换 API 类型为 Go 类型"""
        api_type_lower = api_type.lower().strip()
        return self.type_mapping.get(api_type_lower, 'interface{}')
    
    def should_use_interface(self, field_name: str) -> bool:
        """判断字段是否应该使用 interface{} 类型（处理类型不一致的字段）"""
        # 这些字段在不同的API响应中类型不一致
        flexible_fields = [
            'progress', 'openedby', 'assignedto', 'lasteditedby', 
            'closedby', 'canceledby', 'finishedby', 'team',
            'mailto', 'openedbuild', 'resolvedbuild', 'stories',
            'requirements', 'po', 'qd', 'rd', 'pm', 'createdby',
            'reviewer', 'reviewedby', 'storyfiles', 'deleted',
            'lateststoryversion', 'storyversion', 'latestversion',
            'whitelist', 'blacklist', 'acl'
        ]
        return field_name.lower().replace('_', '') in flexible_fields
    
    def to_camel_case(self, snake_str: str) -> str:
        """转换为大驼峰命名"""
        # 处理特殊缩写
        special_words = {
            'id': 'ID',
            'url': 'URL',
            'api': 'API',
            'http': 'HTTP',
            'pm': 'PM',
            'po': 'PO',
            'qd': 'QD',
            'rd': 'RD',
        }
        
        components = snake_str.split('_')
        result = []
        for comp in components:
            comp_lower = comp.lower()
            if comp_lower in special_words:
                result.append(special_words[comp_lower])
            else:
                result.append(comp.capitalize())
        return ''.join(result)
    
    def parse_json_example(self, json_str: str) -> Dict[str, Any]:
        """解析 JSON 示例"""
        if not json_str:
            return {}
        
        try:
            return json.loads(json_str)
        except:
            return {}
    
    def infer_go_type_from_value(self, value: Any) -> str:
        """从值推断 Go 类型"""
        if value is None:
            return 'interface{}'
        elif isinstance(value, bool):
            return 'bool'
        elif isinstance(value, int):
            return 'int'
        elif isinstance(value, float):
            return 'float64'
        elif isinstance(value, str):
            # 尝试识别日期时间格式
            if re.match(r'\d{4}-\d{2}-\d{2}', value):
                return 'string'
            # 空字符串可能在其他地方是数组或对象，使用 interface{}
            if value == "":
                return 'interface{}'
            return 'string'
        elif isinstance(value, list):
            if len(value) > 0:
                item_type = self.infer_go_type_from_value(value[0])
                return f'[]{item_type}'
            return '[]interface{}'
        elif isinstance(value, dict):
            # 空对象可能在其他地方是字符串，使用 interface{}
            if len(value) == 0:
                return 'interface{}'
            return 'map[string]interface{}'
        return 'interface{}'
    
    def generate_struct_from_json(self, json_data: Dict[str, Any], struct_name: str) -> str:
        """从 JSON 数据生成 Go 结构体"""
        if not json_data:
            return ''
        
        lines = [f'type {struct_name} struct {{']
        
        for key, value in json_data.items():
            # 跳过数字开头的字段
            if key and key[0].isdigit():
                continue
                
            field_name = self.to_camel_case(key)
            
            # 对于类型可能不一致的字段，直接使用 interface{}
            if self.should_use_interface(key):
                field_type = 'interface{}'
                comment = ' // 可能是多种类型'
                json_tag = key
                lines.append(f'\t{field_name} {field_type} `json:"{json_tag},omitempty"`{comment}')
                continue
            
            # 处理嵌套对象
            if isinstance(value, dict) and len(value) > 0:
                nested_struct_name = self.to_camel_case(key)
                if nested_struct_name not in self.structs:
                    nested_struct = self.generate_struct_from_json(value, nested_struct_name)
                    if nested_struct:
                        self.structs[nested_struct_name] = nested_struct
                field_type = nested_struct_name
            # 处理数组
            elif isinstance(value, list) and len(value) > 0 and isinstance(value[0], dict):
                item_struct_name = self.to_camel_case(key.rstrip('s'))  # 去掉复数形式
                if item_struct_name not in self.structs:
                    item_struct = self.generate_struct_from_json(value[0], item_struct_name)
                    if item_struct:
                        self.structs[item_struct_name] = item_struct
                field_type = f'[]{item_struct_name}'
            else:
                field_type = self.infer_go_type_from_value(value)
            
            # 生成字段
            json_tag = key
            lines.append(f'\t{field_name} {field_type} `json:"{json_tag},omitempty"`')
        
        lines.append('}')
        return '\n'.join(lines)
    
    def generate_request_struct(self, api: Dict[str, Any], struct_name: str) -> str:
        """生成请求结构体"""
        request_body = api.get('request_body', [])
        if not request_body:
            # 尝试从请求示例生成
            request_example = api.get('request_example', '')
            if request_example:
                json_data = self.parse_json_example(request_example)
                if json_data:
                    return self.generate_struct_from_json(json_data, struct_name)
            return ''
        
        lines = [f'type {struct_name} struct {{']
        
        for field in request_body:
            name = field.get('name', '')
            # 跳过特殊字段
            if name.startswith('∟') or '∟' in name or not name:
                continue
            # 跳过数字开头的字段
            if name and name[0].isdigit():
                continue
                
            field_type = field.get('type', 'string')
            description = field.get('description', '')
            
            field_name = self.to_camel_case(name)
            go_type = self.to_go_type(field_type)
            
            comment = f' // {description}' if description else ''
            lines.append(f'\t{field_name} {go_type} `json:"{name},omitempty"`{comment}')
        
        lines.append('}')
        return '\n'.join(lines)
    
    def generate_response_struct(self, api: Dict[str, Any], struct_name: str) -> str:
        """生成响应结构体"""
        # 优先使用响应示例
        response_example = api.get('response_example', '')
        if response_example:
            json_data = self.parse_json_example(response_example)
            if json_data:
                return self.generate_struct_from_json(json_data, struct_name)
        
        # 如果没有示例，使用响应字段定义
        response_fields = api.get('response', [])
        if not response_fields:
            return ''
        
        lines = [f'type {struct_name} struct {{']
        
        for field in response_fields:
            name = field.get('name', '')
            # 跳过特殊字段（嵌套字段或包含特殊字符）
            if name.startswith('∟') or '∟' in name or not name:
                continue
            # 跳过数字开头的字段
            if name and name[0].isdigit():
                continue
            
            field_name = self.to_camel_case(name)
            
            # 对于类型可能不一致的字段，使用 interface{}
            if self.should_use_interface(name):
                go_type = 'interface{}'
                comment = ' // 可能是多种类型'
            else:
                field_type = field.get('type', 'string')
                description = field.get('description', '')
                go_type = self.to_go_type(field_type)
                comment = f' // {description}' if description else ''
            
            lines.append(f'\t{field_name} {go_type} `json:"{name},omitempty"`{comment}')
        
        lines.append('}')
        return '\n'.join(lines)
    
    def get_function_name(self, api: Dict[str, Any]) -> str:
        """生成函数名"""
        method = api.get('method', 'GET')
        path = api.get('path', '')
        title = api.get('title', '')
        
        # 提取路径中的资源名和参数
        path_parts = []
        has_id_param = False
        
        for p in path.split('/'):
            if not p:
                continue
            if p.startswith(':'):
                has_id_param = True
            else:
                path_parts.append(p)
        
        # 根据 HTTP 方法生成前缀
        method_prefix = {
            'GET': 'Get',
            'POST': 'Create',
            'PUT': 'Update',
            'DELETE': 'Delete',
        }.get(method, method.capitalize())
        
        if path_parts:
            resource = self.to_camel_case('_'.join(path_parts))
            
            # 如果是 GET 请求且有 ID 参数，表示获取单个资源
            if method == 'GET' and has_id_param:
                # 使用单数形式
                if resource.endswith('s'):
                    resource = resource[:-1]
            # 如果是 GET 请求且没有 ID 参数，表示获取列表
            elif method == 'GET' and not has_id_param:
                # 添加 List 前缀
                if len(path_parts) == 1:
                    method_prefix = 'List'
            
            return f'{method_prefix}{resource}'
        
        return f'{method_prefix}Resource'
    
    def generate_client_method(self, api: Dict[str, Any]) -> str:
        """生成客户端方法"""
        method = api.get('method', 'GET')
        path = api.get('path', '')
        title = api.get('title', '')
        
        func_name = self.get_function_name(api)
        
        # 提取路径参数
        path_params = re.findall(r':(\w+)', path)
        
        # 生成函数签名
        params = []
        for param in path_params:
            param_name = param
            params.append(f'{param_name} string')
        
        # 判断是否需要请求体
        request_body = api.get('request_body', [])
        request_example = api.get('request_example', '')
        has_request_body = len(request_body) > 0 or request_example
        
        if has_request_body and method in ['POST', 'PUT']:
            params.append(f'req *{func_name}Request')
        
        param_str = ', '.join(params)
        
        # 生成返回类型
        response_example = api.get('response_example', '')
        has_response = response_example and response_example.strip()
        
        if has_response:
            return_type = f'(*{func_name}Response, error)'
        else:
            return_type = 'error'
        
        lines = []
        lines.append(f'// {func_name} {title}')
        lines.append(f'func (c *Client) {func_name}({param_str}) {return_type} {{')
        
        # 构建路径
        url_path = path
        for param in path_params:
            url_path = url_path.replace(f':{param}', f'%s')
        
        if path_params:
            path_args = ', '.join(path_params)
            lines.append(f'\tpath := fmt.Sprintf("{url_path}", {path_args})')
        else:
            lines.append(f'\tpath := "{path}"')
        
        # 发送请求
        if has_request_body and method in ['POST', 'PUT']:
            lines.append(f'\tbody, _ := json.Marshal(req)')
            lines.append(f'\tresp, err := c.doRequest("{method}", path, body)')
        else:
            lines.append(f'\tresp, err := c.doRequest("{method}", path, nil)')
        
        lines.append(f'\tif err != nil {{')
        if has_response:
            lines.append(f'\t\treturn nil, err')
        else:
            lines.append(f'\t\treturn err')
        lines.append(f'\t}}')
        lines.append(f'\tdefer resp.Body.Close()')
        lines.append('')
        
        # 解析响应
        if has_response:
            lines.append(f'\tvar result {func_name}Response')
            lines.append(f'\tif err := json.NewDecoder(resp.Body).Decode(&result); err != nil {{')
            lines.append(f'\t\treturn nil, err')
            lines.append(f'\t}}')
            lines.append('')
            lines.append(f'\treturn &result, nil')
        else:
            lines.append(f'\treturn nil')
        
        lines.append('}')
        lines.append('')
        
        return '\n'.join(lines)
    
    def generate_types_file(self) -> str:
        """生成类型定义文件"""
        lines = []
        lines.append('package zentao')
        lines.append('')
        lines.append('// 通用类型定义')
        lines.append('')
        
        # 添加通用的 User 类型
        lines.append('type User struct {')
        lines.append('\tID       int    `json:"id,omitempty"`')
        lines.append('\tAccount  string `json:"account,omitempty"`')
        lines.append('\tAvatar   string `json:"avatar,omitempty"`')
        lines.append('\tRealname string `json:"realname,omitempty"`')
        lines.append('}')
        lines.append('')
        
        # 为每个 API 生成请求和响应结构体
        for api in self.apis:
            func_name = self.get_function_name(api)
            
            # 生成请求结构体
            request_body = api.get('request_body', [])
            request_example = api.get('request_example', '')
            if request_body or request_example:
                request_struct = self.generate_request_struct(api, f'{func_name}Request')
                if request_struct:
                    lines.append(f'// {func_name}Request {api.get("title", "")}请求')
                    lines.append(request_struct)
                    lines.append('')
            
            # 生成响应结构体
            response_example = api.get('response_example', '')
            if response_example:
                response_struct = self.generate_response_struct(api, f'{func_name}Response')
                if response_struct:
                    lines.append(f'// {func_name}Response {api.get("title", "")}响应')
                    lines.append(response_struct)
                    lines.append('')
        
        # 添加嵌套结构体
        for struct_name, struct_code in self.structs.items():
            if struct_name not in ['User']:  # 避免重复
                lines.append(struct_code)
                lines.append('')
        
        return '\n'.join(lines)
    
    def generate_client_file(self) -> str:
        """生成客户端文件"""
        lines = []
        lines.append('package zentao')
        lines.append('')
        lines.append('import (')
        lines.append('\t"bytes"')
        lines.append('\t"encoding/json"')
        lines.append('\t"fmt"')
        lines.append('\t"io"')
        lines.append('\t"net/http"')
        lines.append('\t"time"')
        lines.append(')')
        lines.append('')
        lines.append('// Client 禅道 API 客户端')
        lines.append('type Client struct {')
        lines.append('\tbaseURL    string')
        lines.append('\ttoken      string')
        lines.append('\thttpClient *http.Client')
        lines.append('}')
        lines.append('')
        lines.append('// NewClient 创建新的客户端')
        lines.append('func NewClient(baseURL string) *Client {')
        lines.append('\treturn &Client{')
        lines.append('\t\tbaseURL: baseURL,')
        lines.append('\t\thttpClient: &http.Client{')
        lines.append('\t\t\tTimeout: 30 * time.Second,')
        lines.append('\t\t},')
        lines.append('\t}')
        lines.append('}')
        lines.append('')
        lines.append('// SetToken 设置认证 Token')
        lines.append('func (c *Client) SetToken(token string) {')
        lines.append('\tc.token = token')
        lines.append('}')
        lines.append('')
        lines.append('// doRequest 执行 HTTP 请求')
        lines.append('func (c *Client) doRequest(method, path string, body []byte) (*http.Response, error) {')
        lines.append('\turl := c.baseURL + path')
        lines.append('\tvar bodyReader io.Reader')
        lines.append('\tif body != nil {')
        lines.append('\t\tbodyReader = bytes.NewReader(body)')
        lines.append('\t}')
        lines.append('')
        lines.append('\treq, err := http.NewRequest(method, url, bodyReader)')
        lines.append('\tif err != nil {')
        lines.append('\t\treturn nil, err')
        lines.append('\t}')
        lines.append('')
        lines.append('\treq.Header.Set("Content-Type", "application/json")')
        lines.append('\tif c.token != "" {')
        lines.append('\t\treq.Header.Set("Token", c.token)')
        lines.append('\t}')
        lines.append('')
        lines.append('\treturn c.httpClient.Do(req)')
        lines.append('}')
        lines.append('')
        
        # 生成所有 API 方法
        for api in self.apis:
            method_code = self.generate_client_method(api)
            lines.append(method_code)
        
        return '\n'.join(lines)
    
    def generate(self):
        """生成所有代码文件"""
        print("生成 Go 类型定义...")
        types_code = self.generate_types_file()
        with open('zentao/types.go', 'w', encoding='utf-8') as f:
            f.write(types_code)
        print("  [OK] zentao/types.go")
        
        print("生成 Go 客户端代码...")
        client_code = self.generate_client_file()
        with open('zentao/client.go', 'w', encoding='utf-8') as f:
            f.write(client_code)
        print("  [OK] zentao/client.go")


def main():
    """主函数"""
    print("加载解析后的 API 信息...")
    with open('parsed_apis.json', 'r', encoding='utf-8') as f:
        apis = json.load(f)
    
    print(f"共 {len(apis)} 个接口")
    print()
    
    import os
    if not os.path.exists('zentao'):
        os.makedirs('zentao')
    
    generator = GoCodeGenerator(apis)
    generator.generate()
    
    print()
    print("[SUCCESS] Go 代码生成完成！")


if __name__ == '__main__':
    main()

