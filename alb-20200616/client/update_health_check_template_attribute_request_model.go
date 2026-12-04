// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateHealthCheckTemplateAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateHealthCheckTemplateAttributeRequest
	GetDryRun() *bool
	SetHealthCheckCodes(v []*string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckCodes() []*string
	SetHealthCheckConnectPort(v int32) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckConnectPort() *int32
	SetHealthCheckHost(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckHost() *string
	SetHealthCheckHttpVersion(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckHttpVersion() *string
	SetHealthCheckInterval(v int32) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckInterval() *int32
	SetHealthCheckMethod(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckMethod() *string
	SetHealthCheckPath(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckPath() *string
	SetHealthCheckProtocol(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckProtocol() *string
	SetHealthCheckTemplateId(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckTemplateId() *string
	SetHealthCheckTemplateName(v string) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckTemplateName() *string
	SetHealthCheckTimeout(v int32) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthCheckTimeout() *int32
	SetHealthyThreshold(v int32) *UpdateHealthCheckTemplateAttributeRequest
	GetHealthyThreshold() *int32
	SetUnhealthyThreshold(v int32) *UpdateHealthCheckTemplateAttributeRequest
	GetUnhealthyThreshold() *int32
}

type UpdateHealthCheckTemplateAttributeRequest struct {
	// A client token used to ensure the idempotence of the request.
	//
	// You must generate a unique value on your client for each request. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the `RequestId` of the request as the `ClientToken`. The `RequestId` of each request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: Performs a dry run to check the request. The system checks for required parameters, request syntax, and business constraints without performing the operation. If the request is invalid, an error is returned. If the request is valid, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): Sends a normal request. If the request is valid, a **2xx HTTP*	- status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The list of status codes that indicate a healthy state.
	//
	// example:
	//
	// 5
	HealthCheckCodes []*string `json:"HealthCheckCodes,omitempty" xml:"HealthCheckCodes,omitempty" type:"Repeated"`
	// The port used for health checks. Valid values: **0*	- to **65535**.
	//
	// The default value is **0**, which means the health check uses the backend server\"s port.
	//
	// example:
	//
	// 80
	HealthCheckConnectPort *int32 `json:"HealthCheckConnectPort,omitempty" xml:"HealthCheckConnectPort,omitempty"`
	// The domain name used for health checks. Valid values:
	//
	// - **$SERVER_IP*	- (default): The private IP of a backend server. If you specify this value or leave the parameter empty, the load balancing service uses the private IP of the backend server for health checks.
	//
	// - **domain**: A domain name that is 1 to 80 characters long and can contain letters, digits, periods (.), and hyphens (-).
	//
	// > This parameter takes effect only when the `HealthCheckProtocol` parameter is set to **HTTP*	- or **HTTPS**.
	//
	// example:
	//
	// $SERVER_IP
	HealthCheckHost *string `json:"HealthCheckHost,omitempty" xml:"HealthCheckHost,omitempty"`
	// The HTTP version used for health checks.
	//
	// Valid values: **HTTP1.0*	- and **HTTP1.1**.
	//
	// Default value: **HTTP1.1**.
	//
	// > This parameter takes effect only when the `HealthCheckProtocol` parameter is set to **HTTP*	- or **HTTPS**.
	//
	// example:
	//
	// HTTP1.0
	HealthCheckHttpVersion *string `json:"HealthCheckHttpVersion,omitempty" xml:"HealthCheckHttpVersion,omitempty"`
	// The interval between health checks, in seconds. Valid values: **1*	- to **50**. Default value: **2**.
	//
	// example:
	//
	// 5
	HealthCheckInterval *int32 `json:"HealthCheckInterval,omitempty" xml:"HealthCheckInterval,omitempty"`
	// The method used for health checks. Valid values:
	//
	// - **HEAD*	- (default): The default method for health checks on HTTP and HTTPS listeners.
	//
	// - **GET**: If the response body is larger than 8 KB, it is truncated. This does not affect the health check result.
	//
	// - **POST**: The default method for health checks on gRPC listeners.
	//
	// > This parameter takes effect only when the **HealthCheckProtocol*	- parameter is set to **HTTP**, **HTTPS**, or **gRPC**.
	//
	// example:
	//
	// HEAD
	HealthCheckMethod *string `json:"HealthCheckMethod,omitempty" xml:"HealthCheckMethod,omitempty"`
	// The URL used for health checks.
	//
	// The URL must be 1 to 80 characters long. It can contain letters, digits, hyphens (-), forward slashes (/), periods (.), percent signs (%), question marks (?), number signs (#), ampersands (&), and the following extended characters: `_;~!()*[]@$^:\",+`.
	//
	// The URL must start with a forward slash (/).
	//
	// > This parameter takes effect only when the **HealthCheckProtocol*	- parameter is set to **HTTP**, **HTTPS**, or **gRPC**.
	//
	// example:
	//
	// /test/index.html
	HealthCheckPath *string `json:"HealthCheckPath,omitempty" xml:"HealthCheckPath,omitempty"`
	// The protocol used for health checks. Valid values:
	//
	// - **HTTP*	- (default): Checks the health of a backend server by sending an HTTP HEAD or GET request.
	//
	// - **HTTPS**: Checks the health of a backend server by sending an HTTPS HEAD or GET request. HTTPS is more secure than HTTP because it encrypts data.
	//
	// - **TCP**: Checks if a backend server port is reachable by sending a TCP SYN packet.
	//
	// - **gRPC**: Checks the health of a backend server by sending a POST or GET request.
	//
	// example:
	//
	// HTTP
	HealthCheckProtocol *string `json:"HealthCheckProtocol,omitempty" xml:"HealthCheckProtocol,omitempty"`
	// The health check template ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// hct-bp1qjwo61******
	HealthCheckTemplateId *string `json:"HealthCheckTemplateId,omitempty" xml:"HealthCheckTemplateId,omitempty"`
	// The name of the health check template.
	//
	// The name must be 2 to 128 characters long, start with a letter, a Chinese character, or a digit, and can contain letters, Chinese characters, digits, periods (.), underscores (_), hyphens (-), and spaces.
	//
	// example:
	//
	// HealthCheckTemplate1
	HealthCheckTemplateName *string `json:"HealthCheckTemplateName,omitempty" xml:"HealthCheckTemplateName,omitempty"`
	// The timeout period, in seconds, for a health check response. A health check fails if a backend server does not respond within this period.
	//
	// Valid values: **1*	- to **300**. Default value: **5**.
	//
	// example:
	//
	// 3
	HealthCheckTimeout *int32 `json:"HealthCheckTimeout,omitempty" xml:"HealthCheckTimeout,omitempty"`
	// The number of consecutive successful health checks required to change a backend server\"s status from **unhealthy*	- to **healthy**.
	//
	// Valid values: **2*	- to **10**.
	//
	// Default value: **3**.
	//
	// example:
	//
	// 4
	HealthyThreshold *int32 `json:"HealthyThreshold,omitempty" xml:"HealthyThreshold,omitempty"`
	// The number of consecutive failed health checks required to change a backend server\"s status from **healthy*	- to **unhealthy**.
	//
	// Valid values: **2*	- to **10**.
	//
	// Default value: **3**.
	//
	// example:
	//
	// 4
	UnhealthyThreshold *int32 `json:"UnhealthyThreshold,omitempty" xml:"UnhealthyThreshold,omitempty"`
}

func (s UpdateHealthCheckTemplateAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateHealthCheckTemplateAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckCodes() []*string {
	return s.HealthCheckCodes
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckConnectPort() *int32 {
	return s.HealthCheckConnectPort
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckHost() *string {
	return s.HealthCheckHost
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckHttpVersion() *string {
	return s.HealthCheckHttpVersion
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckInterval() *int32 {
	return s.HealthCheckInterval
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckMethod() *string {
	return s.HealthCheckMethod
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckPath() *string {
	return s.HealthCheckPath
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckProtocol() *string {
	return s.HealthCheckProtocol
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckTemplateId() *string {
	return s.HealthCheckTemplateId
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckTemplateName() *string {
	return s.HealthCheckTemplateName
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthCheckTimeout() *int32 {
	return s.HealthCheckTimeout
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetHealthyThreshold() *int32 {
	return s.HealthyThreshold
}

func (s *UpdateHealthCheckTemplateAttributeRequest) GetUnhealthyThreshold() *int32 {
	return s.UnhealthyThreshold
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetClientToken(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetDryRun(v bool) *UpdateHealthCheckTemplateAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckCodes(v []*string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckCodes = v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckConnectPort(v int32) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckConnectPort = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckHost(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckHost = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckHttpVersion(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckHttpVersion = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckInterval(v int32) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckInterval = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckMethod(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckMethod = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckPath(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckPath = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckProtocol(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckProtocol = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckTemplateId(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckTemplateId = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckTemplateName(v string) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckTemplateName = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthCheckTimeout(v int32) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthCheckTimeout = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetHealthyThreshold(v int32) *UpdateHealthCheckTemplateAttributeRequest {
	s.HealthyThreshold = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) SetUnhealthyThreshold(v int32) *UpdateHealthCheckTemplateAttributeRequest {
	s.UnhealthyThreshold = &v
	return s
}

func (s *UpdateHealthCheckTemplateAttributeRequest) Validate() error {
	return dara.Validate(s)
}
