// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeDesktopServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountId(v string) *InvokeDesktopServiceRequest
	GetAccountId() *string
	SetContentType(v string) *InvokeDesktopServiceRequest
	GetContentType() *string
	SetHeaderJson(v string) *InvokeDesktopServiceRequest
	GetHeaderJson() *string
	SetHost(v string) *InvokeDesktopServiceRequest
	GetHost() *string
	SetMethod(v string) *InvokeDesktopServiceRequest
	GetMethod() *string
	SetParamJson(v string) *InvokeDesktopServiceRequest
	GetParamJson() *string
	SetPath(v string) *InvokeDesktopServiceRequest
	GetPath() *string
	SetSandboxId(v string) *InvokeDesktopServiceRequest
	GetSandboxId() *string
}

type InvokeDesktopServiceRequest struct {
	// This parameter is required.
	AccountId   *string `json:"accountId,omitempty" xml:"accountId,omitempty"`
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	HeaderJson  *string `json:"headerJson,omitempty" xml:"headerJson,omitempty"`
	Host        *string `json:"host,omitempty" xml:"host,omitempty"`
	Method      *string `json:"method,omitempty" xml:"method,omitempty"`
	ParamJson   *string `json:"paramJson,omitempty" xml:"paramJson,omitempty"`
	Path        *string `json:"path,omitempty" xml:"path,omitempty"`
	// This parameter is required.
	SandboxId *string `json:"sandboxId,omitempty" xml:"sandboxId,omitempty"`
}

func (s InvokeDesktopServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s InvokeDesktopServiceRequest) GoString() string {
	return s.String()
}

func (s *InvokeDesktopServiceRequest) GetAccountId() *string {
	return s.AccountId
}

func (s *InvokeDesktopServiceRequest) GetContentType() *string {
	return s.ContentType
}

func (s *InvokeDesktopServiceRequest) GetHeaderJson() *string {
	return s.HeaderJson
}

func (s *InvokeDesktopServiceRequest) GetHost() *string {
	return s.Host
}

func (s *InvokeDesktopServiceRequest) GetMethod() *string {
	return s.Method
}

func (s *InvokeDesktopServiceRequest) GetParamJson() *string {
	return s.ParamJson
}

func (s *InvokeDesktopServiceRequest) GetPath() *string {
	return s.Path
}

func (s *InvokeDesktopServiceRequest) GetSandboxId() *string {
	return s.SandboxId
}

func (s *InvokeDesktopServiceRequest) SetAccountId(v string) *InvokeDesktopServiceRequest {
	s.AccountId = &v
	return s
}

func (s *InvokeDesktopServiceRequest) SetContentType(v string) *InvokeDesktopServiceRequest {
	s.ContentType = &v
	return s
}

func (s *InvokeDesktopServiceRequest) SetHeaderJson(v string) *InvokeDesktopServiceRequest {
	s.HeaderJson = &v
	return s
}

func (s *InvokeDesktopServiceRequest) SetHost(v string) *InvokeDesktopServiceRequest {
	s.Host = &v
	return s
}

func (s *InvokeDesktopServiceRequest) SetMethod(v string) *InvokeDesktopServiceRequest {
	s.Method = &v
	return s
}

func (s *InvokeDesktopServiceRequest) SetParamJson(v string) *InvokeDesktopServiceRequest {
	s.ParamJson = &v
	return s
}

func (s *InvokeDesktopServiceRequest) SetPath(v string) *InvokeDesktopServiceRequest {
	s.Path = &v
	return s
}

func (s *InvokeDesktopServiceRequest) SetSandboxId(v string) *InvokeDesktopServiceRequest {
	s.SandboxId = &v
	return s
}

func (s *InvokeDesktopServiceRequest) Validate() error {
	return dara.Validate(s)
}
