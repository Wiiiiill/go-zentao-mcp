#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
解析 origin.json 中的 HTML 接口文档，提取 API 信息
"""

import json
import re
from html.parser import HTMLParser
from typing import List, Dict, Any


class APIParser:
    """API 文档解析器"""
    
    def __init__(self, html_content: str):
        self.html = html_content
        self.api_info = {
            'method': '',
            'path': '',
            'title': '',
            'description': '',
            'base_url': '',
            'headers': [],
            'params': [],
            'request_body': [],
            'request_example': '',
            'response': [],
            'response_example': ''
        }
    
    def extract_text_between(self, start_tag: str, end_tag: str, content: str = None) -> str:
        """提取两个标签之间的文本"""
        if content is None:
            content = self.html
        
        pattern = f'{re.escape(start_tag)}(.*?){re.escape(end_tag)}'
        match = re.search(pattern, content, re.DOTALL)
        return match.group(1).strip() if match else ''
    
    def extract_base_url(self) -> str:
        """提取基路径"""
        pattern = r'请求基路径:\s*([^<]+)'
        match = re.search(pattern, self.html)
        return match.group(1).strip() if match else ''
    
    def extract_method_and_path(self) -> tuple:
        """提取 HTTP 方法和路径"""
        method_match = re.search(r'<div class="http-method label">([^<]+)</div>', self.html)
        path_match = re.search(r'<div class="path" title="([^"]+)">', self.html)
        
        method = method_match.group(1).strip() if method_match else ''
        path = path_match.group(1).strip() if path_match else ''
        
        return method, path
    
    def extract_title(self) -> str:
        """提取接口标题"""
        match = re.search(r'<h2 class="title" title="([^"]+)">', self.html)
        return match.group(1).strip() if match else ''
    
    def parse_table(self, table_html: str) -> List[Dict[str, str]]:
        """解析表格内容"""
        rows = []
        
        # 提取所有 tbody 中的 tr
        tbody_match = re.search(r'<tbody>(.*?)</tbody>', table_html, re.DOTALL)
        if not tbody_match:
            return rows
        
        tbody = tbody_match.group(1)
        tr_pattern = r'<tr>(.*?)</tr>'
        
        for tr_match in re.finditer(tr_pattern, tbody, re.DOTALL):
            tr_content = tr_match.group(1)
            
            # 提取所有 td 内容
            td_pattern = r'<td[^>]*>(.*?)</td>'
            tds = re.findall(td_pattern, tr_content, re.DOTALL)
            
            if len(tds) >= 4:
                # 清理 HTML 标签
                tds = [re.sub(r'<[^>]+>', '', td).strip() for td in tds]
                
                row = {
                    'name': tds[0],
                    'type': tds[1],
                    'required': tds[2],
                    'description': tds[3] if len(tds) > 3 else ''
                }
                rows.append(row)
        
        return rows
    
    def extract_tables(self):
        """提取所有表格内容"""
        # 提取请求头
        headers_pattern = r'<h3 class="title">请求头</h3>(.*?)<table.*?>(.*?)</table>'
        headers_match = re.search(headers_pattern, self.html, re.DOTALL)
        if headers_match:
            self.api_info['headers'] = self.parse_table(headers_match.group(0))
        
        # 提取请求参数
        params_pattern = r'<h3 class="title">请求参数</h3>(.*?)<table.*?>(.*?)</table>'
        params_match = re.search(params_pattern, self.html, re.DOTALL)
        if params_match:
            self.api_info['params'] = self.parse_table(params_match.group(0))
        
        # 提取请求体
        body_pattern = r'<h3 class="title">请求体</h3>(.*?)<table.*?>(.*?)</table>'
        body_match = re.search(body_pattern, self.html, re.DOTALL)
        if body_match:
            self.api_info['request_body'] = self.parse_table(body_match.group(0))
        
        # 提取响应
        response_pattern = r'<h3 class="title">请求响应</h3>(.*?)<table.*?>(.*?)</table>'
        response_match = re.search(response_pattern, self.html, re.DOTALL)
        if response_match:
            self.api_info['response'] = self.parse_table(response_match.group(0))
    
    def extract_examples(self):
        """提取示例"""
        # 请求示例
        req_example_pattern = r'<h3 class="title">请求示例</h3>\s*<pre><code>(.*?)</code></pre>'
        req_match = re.search(req_example_pattern, self.html, re.DOTALL)
        if req_match:
            self.api_info['request_example'] = req_match.group(1).strip()
        
        # 响应示例
        resp_example_pattern = r'<h3 class="title">响应示例</h3>\s*<pre><code>(.*?)</code></pre>'
        resp_match = re.search(resp_example_pattern, self.html, re.DOTALL)
        if resp_match:
            self.api_info['response_example'] = resp_match.group(1).strip()
    
    def parse(self) -> Dict[str, Any]:
        """解析 API 文档"""
        self.api_info['base_url'] = self.extract_base_url()
        self.api_info['method'], self.api_info['path'] = self.extract_method_and_path()
        self.api_info['title'] = self.extract_title()
        self.extract_tables()
        self.extract_examples()
        
        return self.api_info


def parse_origin_json(file_path: str) -> List[Dict[str, Any]]:
    """解析 origin.json 文件"""
    with open(file_path, 'r', encoding='utf-8') as f:
        html_list = json.load(f)
    
    apis = []
    for idx, html_content in enumerate(html_list):
        print(f"解析第 {idx + 1}/{len(html_list)} 个接口...")
        parser = APIParser(html_content)
        api_info = parser.parse()
        apis.append(api_info)
    
    return apis


def main():
    """主函数"""
    print("开始解析 origin.json...")
    apis = parse_origin_json('origin.json')
    
    # 保存解析结果
    output_file = 'parsed_apis.json'
    with open(output_file, 'w', encoding='utf-8') as f:
        json.dump(apis, f, ensure_ascii=False, indent=2)
    
    print(f"\n解析完成！共 {len(apis)} 个接口")
    print(f"结果已保存到: {output_file}")
    
    # 打印接口列表
    print("\n接口列表:")
    for api in apis:
        print(f"  {api['method']:6} {api['path']:30} - {api['title']}")


if __name__ == '__main__':
    main()

