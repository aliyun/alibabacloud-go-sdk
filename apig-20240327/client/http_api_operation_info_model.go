// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iHttpApiOperationInfo interface {
	dara.Model
	String() string
	GoString() string
	SetAuthConfig(v *AuthConfig) *HttpApiOperationInfo
	GetAuthConfig() *AuthConfig
	SetCreateTimestamp(v int64) *HttpApiOperationInfo
	GetCreateTimestamp() *int64
	SetDeployConfigs(v []*HttpApiDeployConfig) *HttpApiOperationInfo
	GetDeployConfigs() []*HttpApiDeployConfig
	SetDescription(v string) *HttpApiOperationInfo
	GetDescription() *string
	SetEnableAuth(v bool) *HttpApiOperationInfo
	GetEnableAuth() *bool
	SetMethod(v string) *HttpApiOperationInfo
	GetMethod() *string
	SetMock(v *HttpApiMockContract) *HttpApiOperationInfo
	GetMock() *HttpApiMockContract
	SetName(v string) *HttpApiOperationInfo
	GetName() *string
	SetOperationId(v string) *HttpApiOperationInfo
	GetOperationId() *string
	SetPath(v string) *HttpApiOperationInfo
	GetPath() *string
	SetRequest(v *HttpApiRequestContract) *HttpApiOperationInfo
	GetRequest() *HttpApiRequestContract
	SetResponse(v *HttpApiResponseContract) *HttpApiOperationInfo
	GetResponse() *HttpApiResponseContract
	SetStatus(v string) *HttpApiOperationInfo
	GetStatus() *string
	SetSystemParameters(v *HttpApiSystemParameters) *HttpApiOperationInfo
	GetSystemParameters() *HttpApiSystemParameters
}

type HttpApiOperationInfo struct {
	// The permission authentication configuration.
	AuthConfig *AuthConfig `json:"authConfig,omitempty" xml:"authConfig,omitempty"`
	// The creation timestamp.
	//
	// example:
	//
	// 1719386834548
	CreateTimestamp *int64 `json:"createTimestamp,omitempty" xml:"createTimestamp,omitempty"`
	// The API operation backend service deployment information.
	DeployConfigs []*HttpApiDeployConfig `json:"deployConfigs,omitempty" xml:"deployConfigs,omitempty" type:"Repeated"`
	// The description.
	//
	// example:
	//
	// Retrieve user information
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether authentication is enabled.
	//
	// example:
	//
	// true
	EnableAuth *bool `json:"enableAuth,omitempty" xml:"enableAuth,omitempty"`
	// The API operation method.
	//
	// example:
	//
	// GET
	Method *string `json:"method,omitempty" xml:"method,omitempty"`
	// The API operation mock parameter settings.
	Mock *HttpApiMockContract `json:"mock,omitempty" xml:"mock,omitempty"`
	// The API operation name.
	//
	// example:
	//
	// GetUserInfo
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The API operation ID.
	//
	// example:
	//
	// op-xxx
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// The API operation path.
	//
	// example:
	//
	// /user/123
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The API operation request parameter definition.
	Request *HttpApiRequestContract `json:"request,omitempty" xml:"request,omitempty"`
	// The API operation response parameter definition.
	Response *HttpApiResponseContract `json:"response,omitempty" xml:"response,omitempty"`
	// The publish status of the API operation on the gateway.
	//
	// example:
	//
	// Deployed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// Maps the system parameters of the current API operation to backend request headers or query parameters. Each source can be configured only once across the two locations.
	SystemParameters *HttpApiSystemParameters `json:"systemParameters,omitempty" xml:"systemParameters,omitempty"`
}

func (s HttpApiOperationInfo) String() string {
	return dara.Prettify(s)
}

func (s HttpApiOperationInfo) GoString() string {
	return s.String()
}

func (s *HttpApiOperationInfo) GetAuthConfig() *AuthConfig {
	return s.AuthConfig
}

func (s *HttpApiOperationInfo) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *HttpApiOperationInfo) GetDeployConfigs() []*HttpApiDeployConfig {
	return s.DeployConfigs
}

func (s *HttpApiOperationInfo) GetDescription() *string {
	return s.Description
}

func (s *HttpApiOperationInfo) GetEnableAuth() *bool {
	return s.EnableAuth
}

func (s *HttpApiOperationInfo) GetMethod() *string {
	return s.Method
}

func (s *HttpApiOperationInfo) GetMock() *HttpApiMockContract {
	return s.Mock
}

func (s *HttpApiOperationInfo) GetName() *string {
	return s.Name
}

func (s *HttpApiOperationInfo) GetOperationId() *string {
	return s.OperationId
}

func (s *HttpApiOperationInfo) GetPath() *string {
	return s.Path
}

func (s *HttpApiOperationInfo) GetRequest() *HttpApiRequestContract {
	return s.Request
}

func (s *HttpApiOperationInfo) GetResponse() *HttpApiResponseContract {
	return s.Response
}

func (s *HttpApiOperationInfo) GetStatus() *string {
	return s.Status
}

func (s *HttpApiOperationInfo) GetSystemParameters() *HttpApiSystemParameters {
	return s.SystemParameters
}

func (s *HttpApiOperationInfo) SetAuthConfig(v *AuthConfig) *HttpApiOperationInfo {
	s.AuthConfig = v
	return s
}

func (s *HttpApiOperationInfo) SetCreateTimestamp(v int64) *HttpApiOperationInfo {
	s.CreateTimestamp = &v
	return s
}

func (s *HttpApiOperationInfo) SetDeployConfigs(v []*HttpApiDeployConfig) *HttpApiOperationInfo {
	s.DeployConfigs = v
	return s
}

func (s *HttpApiOperationInfo) SetDescription(v string) *HttpApiOperationInfo {
	s.Description = &v
	return s
}

func (s *HttpApiOperationInfo) SetEnableAuth(v bool) *HttpApiOperationInfo {
	s.EnableAuth = &v
	return s
}

func (s *HttpApiOperationInfo) SetMethod(v string) *HttpApiOperationInfo {
	s.Method = &v
	return s
}

func (s *HttpApiOperationInfo) SetMock(v *HttpApiMockContract) *HttpApiOperationInfo {
	s.Mock = v
	return s
}

func (s *HttpApiOperationInfo) SetName(v string) *HttpApiOperationInfo {
	s.Name = &v
	return s
}

func (s *HttpApiOperationInfo) SetOperationId(v string) *HttpApiOperationInfo {
	s.OperationId = &v
	return s
}

func (s *HttpApiOperationInfo) SetPath(v string) *HttpApiOperationInfo {
	s.Path = &v
	return s
}

func (s *HttpApiOperationInfo) SetRequest(v *HttpApiRequestContract) *HttpApiOperationInfo {
	s.Request = v
	return s
}

func (s *HttpApiOperationInfo) SetResponse(v *HttpApiResponseContract) *HttpApiOperationInfo {
	s.Response = v
	return s
}

func (s *HttpApiOperationInfo) SetStatus(v string) *HttpApiOperationInfo {
	s.Status = &v
	return s
}

func (s *HttpApiOperationInfo) SetSystemParameters(v *HttpApiSystemParameters) *HttpApiOperationInfo {
	s.SystemParameters = v
	return s
}

func (s *HttpApiOperationInfo) Validate() error {
	if s.AuthConfig != nil {
		if err := s.AuthConfig.Validate(); err != nil {
			return err
		}
	}
	if s.DeployConfigs != nil {
		for _, item := range s.DeployConfigs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Mock != nil {
		if err := s.Mock.Validate(); err != nil {
			return err
		}
	}
	if s.Request != nil {
		if err := s.Request.Validate(); err != nil {
			return err
		}
	}
	if s.Response != nil {
		if err := s.Response.Validate(); err != nil {
			return err
		}
	}
	if s.SystemParameters != nil {
		if err := s.SystemParameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}
