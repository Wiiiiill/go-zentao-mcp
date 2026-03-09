package zentao

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client 禅道 API 客户端
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewClient 创建新的客户端
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetToken 设置认证 Token
func (c *Client) SetToken(token string) {
	c.token = token
}

// doRequest 执行 HTTP 请求
func (c *Client) doRequest(method, path string, body []byte) (*http.Response, error) {
	url := c.baseURL + path
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Token", c.token)
	}

	return c.httpClient.Do(req)
}

// CreateTokens 获取Token
func (c *Client) CreateTokens(req *CreateTokensRequest) (*CreateTokensResponse, error) {
	path := "/tokens"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateTokensResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetUser 获取用户信息
func (c *Client) GetUser(id string) (*GetUserResponse, error) {
	path := fmt.Sprintf("/users/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListUser 获取我的个人信息
func (c *Client) ListUser() (*ListUserResponse, error) {
	path := "/user"
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteUsers 删除用户
func (c *Client) DeleteUsers(id string) (*DeleteUsersResponse, error) {
	path := fmt.Sprintf("/users/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteUsersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateUsers 创建用户
func (c *Client) CreateUsers(req *CreateUsersRequest) (*CreateUsersResponse, error) {
	path := "/users"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateUsersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateUsers 修改用户信息
func (c *Client) UpdateUsers(id string, req *UpdateUsersRequest) (*UpdateUsersResponse, error) {
	path := fmt.Sprintf("/users/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateUsersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListUsers 获取用户列表
func (c *Client) ListUsers(page, limit string) (*ListUsersResponse, error) {
	path := fmt.Sprintf("/users?page=%s&limit=%s", page, limit)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListUsersResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListPrograms 获取项目集列表
func (c *Client) ListPrograms() (*ListProgramsResponse, error) {
	path := "/programs"
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListProgramsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdatePrograms 修改项目集
func (c *Client) UpdatePrograms(id string, req *UpdateProgramsRequest) (*UpdateProgramsResponse, error) {
	path := fmt.Sprintf("/programs/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateProgramsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProgram 获取项目集详情
func (c *Client) GetProgram(id string) (*GetProgramResponse, error) {
	path := fmt.Sprintf("/programs/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProgramResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeletePrograms 删除项目集
func (c *Client) DeletePrograms(id string) (*DeleteProgramsResponse, error) {
	path := fmt.Sprintf("/programs/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteProgramsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreatePrograms 创建项目集
func (c *Client) CreatePrograms(req *CreateProgramsRequest) (*CreateProgramsResponse, error) {
	path := "/programs"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProgramsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProducts 创建产品
func (c *Client) CreateProducts(req *CreateProductsRequest) (*CreateProductsResponse, error) {
	path := "/products"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListProducts 获取产品列表
func (c *Client) ListProducts() (*ListProductsResponse, error) {
	path := "/products"
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListProductsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProduct 获取产品详情
func (c *Client) GetProduct(id string) (*GetProductResponse, error) {
	path := fmt.Sprintf("/products/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProductResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateProduct 编辑产品
func (c *Client) UpdateProduct(id string, req *UpdateProductRequest) (*UpdateProductResponse, error) {
	path := fmt.Sprintf("/product/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateProductResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteProduct 删除产品
func (c *Client) DeleteProduct(id string) (*DeleteProductResponse, error) {
	path := fmt.Sprintf("/product/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteProductResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProductsPlans 创建计划
func (c *Client) CreateProductsPlans(id string, req *CreateProductsPlansRequest) (*CreateProductsPlansResponse, error) {
	path := fmt.Sprintf("/products/%s/plans", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductsPlansResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProductsPlan 获取产品计划列表
func (c *Client) GetProductsPlan(id string) (*GetProductsPlanResponse, error) {
	path := fmt.Sprintf("/products/%s/plans", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProductsPlanResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProductplan 获取计划详情
func (c *Client) GetProductplan(id string) (*GetProductplanResponse, error) {
	path := fmt.Sprintf("/productplans/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProductplanResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateProductplans 修改计划
func (c *Client) UpdateProductplans(id string, req *UpdateProductplansRequest) (*UpdateProductplansResponse, error) {
	path := fmt.Sprintf("/productplans/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateProductplansResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteProductsplan 删除计划
func (c *Client) DeleteProductsplan(id string) (*DeleteProductsplanResponse, error) {
	path := fmt.Sprintf("/productsplan/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteProductsplanResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProductplansLinkstories 产品计划关联需求
func (c *Client) CreateProductplansLinkstories(id string, req *CreateProductplansLinkstoriesRequest) (*CreateProductplansLinkstoriesResponse, error) {
	path := fmt.Sprintf("/productplans/%s/linkstories", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductplansLinkstoriesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProductplansUnlinkstories 产品计划取消关联需求
func (c *Client) CreateProductplansUnlinkstories(id string, req *CreateProductplansUnlinkstoriesRequest) (*CreateProductplansUnlinkstoriesResponse, error) {
	path := fmt.Sprintf("/productplans/%s/unlinkstories", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductplansUnlinkstoriesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProductsLinkbugs 产品计划关联Bug
func (c *Client) CreateProductsLinkbugs(id string, req *CreateProductsLinkbugsRequest) (*CreateProductsLinkbugsResponse, error) {
	path := fmt.Sprintf("/products/%s/linkBugs", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductsLinkbugsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProductplansUnlinkbugs 产品计划取消关联Bug
func (c *Client) CreateProductplansUnlinkbugs(id string, req *CreateProductplansUnlinkbugsRequest) (*CreateProductplansUnlinkbugsResponse, error) {
	path := fmt.Sprintf("/productplans/%s/unlinkbugs", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductplansUnlinkbugsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProjectsRelease 获取项目发布列表
func (c *Client) GetProjectsRelease(id string) (*GetProjectsReleaseResponse, error) {
	path := fmt.Sprintf("/projects/%s/releases", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProjectsReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProductsRelease 获取产品发布列表
func (c *Client) GetProductsRelease(id string) (*GetProductsReleaseResponse, error) {
	path := fmt.Sprintf("/products/%s/releases", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProductsReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProjectsStorie 获取项目需求列表
func (c *Client) GetProjectsStorie(id string) (*GetProjectsStorieResponse, error) {
	path := fmt.Sprintf("/projects/%s/stories", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProjectsStorieResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateStoriesChange 变更需求
func (c *Client) CreateStoriesChange(id string, req *CreateStoriesChangeRequest) (*CreateStoriesChangeResponse, error) {
	path := fmt.Sprintf("/stories/%s/change", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateStoriesChangeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProductsStorie 获取产品需求列表
func (c *Client) GetProductsStorie(id string) (*GetProductsStorieResponse, error) {
	path := fmt.Sprintf("/products/%s/stories", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProductsStorieResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateStories 创建需求
func (c *Client) CreateStories(req *CreateStoriesRequest) (*CreateStoriesResponse, error) {
	path := "/stories"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateStoriesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetExecutionsStorie 获取执行需求列表
func (c *Client) GetExecutionsStorie(id string) (*GetExecutionsStorieResponse, error) {
	path := fmt.Sprintf("/executions/%s/stories", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetExecutionsStorieResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetStorie 获取需求详情
func (c *Client) GetStorie(id string) (*GetStorieResponse, error) {
	path := fmt.Sprintf("/stories/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetStorieResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteStories 删除需求
func (c *Client) DeleteStories(id string) (*DeleteStoriesResponse, error) {
	path := fmt.Sprintf("/stories/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteStoriesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateStories 修改需求其他字段
func (c *Client) UpdateStories(id string, req *UpdateStoriesRequest) (*UpdateStoriesResponse, error) {
	path := fmt.Sprintf("/stories/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateStoriesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProjects 创建项目
func (c *Client) CreateProjects(req *CreateProjectsRequest) (*CreateProjectsResponse, error) {
	path := "/projects"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProjectsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListProjects 获取项目列表
func (c *Client) ListProjects() (*ListProjectsResponse, error) {
	path := "/projects"
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListProjectsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProject 获取项目详情
func (c *Client) GetProject(id string) (*GetProjectResponse, error) {
	path := fmt.Sprintf("/projects/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProjectResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateProjects 修改项目
func (c *Client) UpdateProjects(id string, req *UpdateProjectsRequest) (*UpdateProjectsResponse, error) {
	path := fmt.Sprintf("/projects/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateProjectsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteProjects 删除项目
func (c *Client) DeleteProjects(id string) (*DeleteProjectsResponse, error) {
	path := fmt.Sprintf("/projects/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteProjectsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProjectsBuild 获取项目版本列表
func (c *Client) GetProjectsBuild(id string) (*GetProjectsBuildResponse, error) {
	path := fmt.Sprintf("/projects/%s/builds", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProjectsBuildResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetExecutionsBuild 获取执行版本列表
func (c *Client) GetExecutionsBuild(id string) (*GetExecutionsBuildResponse, error) {
	path := fmt.Sprintf("/executions/%s/builds", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetExecutionsBuildResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateBuilds 修改版本
func (c *Client) UpdateBuilds(id string) (*UpdateBuildsResponse, error) {
	path := fmt.Sprintf("/builds/%s", id)
	resp, err := c.doRequest("PUT", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateBuildsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProjectsBuilds 创建版本
func (c *Client) CreateProjectsBuilds(id string, req *CreateProjectsBuildsRequest) (*CreateProjectsBuildsResponse, error) {
	path := fmt.Sprintf("/projects/%s/builds", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProjectsBuildsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetBuild 获取版本详情
func (c *Client) GetBuild(id string) (*GetBuildResponse, error) {
	path := fmt.Sprintf("/builds/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetBuildResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteBuilds 删除版本
func (c *Client) DeleteBuilds(id string) (*DeleteBuildsResponse, error) {
	path := fmt.Sprintf("/builds/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteBuildsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProjectsExecution 获取项目的执行列表
func (c *Client) GetProjectsExecution(id string) (*GetProjectsExecutionResponse, error) {
	path := fmt.Sprintf("/projects/%s/executions", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProjectsExecutionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProjectsExecutions 创建执行
func (c *Client) CreateProjectsExecutions(id string, req *CreateProjectsExecutionsRequest) (*CreateProjectsExecutionsResponse, error) {
	path := fmt.Sprintf("/projects/%s/executions", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProjectsExecutionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateExecutions 修改执行
func (c *Client) UpdateExecutions(id string, req *UpdateExecutionsRequest) (*UpdateExecutionsResponse, error) {
	path := fmt.Sprintf("/executions/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateExecutionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetExecution 查看执行详情
func (c *Client) GetExecution(id string) (*GetExecutionResponse, error) {
	path := fmt.Sprintf("/executions/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetExecutionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteExecutions 删除执行
func (c *Client) DeleteExecutions(id string) (*DeleteExecutionsResponse, error) {
	path := fmt.Sprintf("/executions/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteExecutionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetExecutionsTask 获取执行任务列表
func (c *Client) GetExecutionsTask(id string) (*GetExecutionsTaskResponse, error) {
	path := fmt.Sprintf("/executions/%s/tasks", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetExecutionsTaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetTask 获取任务详情
func (c *Client) GetTask(id string) (*GetTaskResponse, error) {
	path := fmt.Sprintf("/tasks/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetTaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateExecutionsTasks 创建任务
func (c *Client) CreateExecutionsTasks(id string, req *CreateExecutionsTasksRequest) (*CreateExecutionsTasksResponse, error) {
	path := fmt.Sprintf("/executions/%s/tasks", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateExecutionsTasksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteTasks 删除任务
func (c *Client) DeleteTasks(id string) (*DeleteTasksResponse, error) {
	path := fmt.Sprintf("/tasks/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteTasksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateTasks 修改任务
func (c *Client) UpdateTasks(id string, req *UpdateTasksRequest) (*UpdateTasksResponse, error) {
	path := fmt.Sprintf("/tasks/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateTasksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProductsBug 获取产品Bug列表
func (c *Client) GetProductsBug(id string) (*GetProductsBugResponse, error) {
	path := fmt.Sprintf("/products/%s/bugs", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProductsBugResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProductsBugs 创建Bug
func (c *Client) CreateProductsBugs(id string, req *CreateProductsBugsRequest) (*CreateProductsBugsResponse, error) {
	path := fmt.Sprintf("/products/%s/bugs", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductsBugsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateBugs 修改Bug
func (c *Client) UpdateBugs(id string, req *UpdateBugsRequest) (*UpdateBugsResponse, error) {
	path := fmt.Sprintf("/bugs/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateBugsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetBug 获取Bug详情
func (c *Client) GetBug(id string) (*GetBugResponse, error) {
	path := fmt.Sprintf("/bugs/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetBugResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteBugs 删除Bug
func (c *Client) DeleteBugs(id string) (*DeleteBugsResponse, error) {
	path := fmt.Sprintf("/bugs/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteBugsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProductsTestcase 获取产品用例列表
func (c *Client) GetProductsTestcase(id string) (*GetProductsTestcaseResponse, error) {
	path := fmt.Sprintf("/products/%s/testcases", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProductsTestcaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateProductsTestcases 创建用例
func (c *Client) CreateProductsTestcases(id string, req *CreateProductsTestcasesRequest) (*CreateProductsTestcasesResponse, error) {
	path := fmt.Sprintf("/products/%s/testcases", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateProductsTestcasesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetTestcase 获取用例详情
func (c *Client) GetTestcase(id string) (*GetTestcaseResponse, error) {
	path := fmt.Sprintf("/testcases/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetTestcaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateTestcases 修改用例
func (c *Client) UpdateTestcases(id string, req *UpdateTestcasesRequest) (*UpdateTestcasesResponse, error) {
	path := fmt.Sprintf("/testcases/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateTestcasesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteTestcases 删除用例
func (c *Client) DeleteTestcases(id string) (*DeleteTestcasesResponse, error) {
	path := fmt.Sprintf("/testcases/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteTestcasesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListTesttasks 获取测试单列表
func (c *Client) ListTesttasks() (*ListTesttasksResponse, error) {
	path := "/testtasks"
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListTesttasksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetProjectsTesttask 获取项目的测试单
func (c *Client) GetProjectsTesttask(id string) (*GetProjectsTesttaskResponse, error) {
	path := fmt.Sprintf("/projects/%s/testtasks", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetProjectsTesttaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetTesttask 获取测试单详情
func (c *Client) GetTesttask(id string) error {
	path := fmt.Sprintf("/testtasks/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

// ListFeedbacks 获取反馈列表
func (c *Client) ListFeedbacks() (*ListFeedbacksResponse, error) {
	path := "/feedbacks"
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListFeedbacksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetFeedback 获取反馈详情
func (c *Client) GetFeedback(id string) (*GetFeedbackResponse, error) {
	path := fmt.Sprintf("/feedbacks/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetFeedbackResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateFeedbacks 修改反馈
func (c *Client) UpdateFeedbacks(id string, req *UpdateFeedbacksRequest) (*UpdateFeedbacksResponse, error) {
	path := fmt.Sprintf("/feedbacks/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateFeedbacksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteFeedbacks 删除反馈
func (c *Client) DeleteFeedbacks(id string) (*DeleteFeedbacksResponse, error) {
	path := fmt.Sprintf("/feedbacks/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteFeedbacksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateFeedbacksAssign 指派反馈
func (c *Client) CreateFeedbacksAssign(id string, req *CreateFeedbacksAssignRequest) (*CreateFeedbacksAssignResponse, error) {
	path := fmt.Sprintf("/feedbacks/%s/assign", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateFeedbacksAssignResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateFeedbacksClose 关闭反馈
func (c *Client) CreateFeedbacksClose(id string, req *CreateFeedbacksCloseRequest) (*CreateFeedbacksCloseResponse, error) {
	path := fmt.Sprintf("/feedbacks/%s/close", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateFeedbacksCloseResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateFeedbacks 创建反馈
func (c *Client) CreateFeedbacks(req *CreateFeedbacksRequest) (*CreateFeedbacksResponse, error) {
	path := "/feedbacks"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateFeedbacksResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListTickets 获取工单列表
func (c *Client) ListTickets() (*ListTicketsResponse, error) {
	path := "/tickets"
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result ListTicketsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetTicket 获取工单详情
func (c *Client) GetTicket(id string) (*GetTicketResponse, error) {
	path := fmt.Sprintf("/tickets/%s", id)
	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GetTicketResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateTickets 修改工单
func (c *Client) UpdateTickets(id string, req *UpdateTicketsRequest) (*UpdateTicketsResponse, error) {
	path := fmt.Sprintf("/tickets/%s", id)
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("PUT", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result UpdateTicketsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateTickets 创建工单
func (c *Client) CreateTickets(req *CreateTicketsRequest) (*CreateTicketsResponse, error) {
	path := "/tickets"
	body, _ := json.Marshal(req)
	resp, err := c.doRequest("POST", path, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result CreateTicketsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteTickets 删除工单
func (c *Client) DeleteTickets(id string) (*DeleteTicketsResponse, error) {
	path := fmt.Sprintf("/tickets/%s", id)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result DeleteTicketsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
