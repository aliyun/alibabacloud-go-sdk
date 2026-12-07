// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubStatusHistoryShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetSubStatusHistoryShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetSubStatusHistoryShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetSubStatusHistoryShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *GetSubStatusHistoryShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *GetSubStatusHistoryShrinkRequest
	GetH() *string
	SetInstanceId(v string) *GetSubStatusHistoryShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetSubStatusHistoryShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *GetSubStatusHistoryShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *GetSubStatusHistoryShrinkRequest
	GetToken() *string
	SetYunKp(v string) *GetSubStatusHistoryShrinkRequest
	GetYunKp() *string
}

type GetSubStatusHistoryShrinkRequest struct {
	// The legacy authentication parameter. You do not need to provide an AccessKey ID in this field for the current operation.
	//
	// example:
	//
	// accessId
	AccessId *string `json:"accessId,omitempty" xml:"accessId,omitempty"`
	// The legacy authentication parameter. You do not need to provide an AccessKey secret in this field for the current operation.
	//
	// example:
	//
	// accessKey
	AccessKey *string `json:"accessKey,omitempty" xml:"accessKey,omitempty"`
	// The legacy authentication parameter. You can omit this parameter because the current operation uses the request identity to access the job instance.
	//
	// example:
	//
	// BEARER_TOKEN
	AuthType *string `json:"authType,omitempty" xml:"authType,omitempty"`
	// The extended query parameters. Use a JSON object in which both keys and values are strings. If you omit this parameter, an empty object is used.
	//
	// example:
	//
	// {}
	ExtendParamsShrink *string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
	// The MaxCompute service registration endpoint.
	//
	// example:
	//
	// https://service.cn-hangzhou.maxcompute.aliyun.com/api
	H *string `json:"h,omitempty" xml:"h,omitempty"`
	// The instance ID, which is obtained from the instance path parameter. You can omit this query parameter.
	//
	// example:
	//
	// 20261204000000000example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The project name, which is obtained from the project path parameter. You can omit this query parameter.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The list of subkeys used by the selected LogView data items. If you omit this parameter, an empty list is used.
	//
	// example:
	//
	// []
	SubkeysShrink *string `json:"subkeys,omitempty" xml:"subkeys,omitempty"`
	// The legacy authentication parameter. You do not need to provide a token in this field for the current operation.
	//
	// example:
	//
	// token
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
	// The legacy account identifier. You can omit this parameter because the current operation uses the request identity.
	//
	// example:
	//
	// yunKp
	YunKp *string `json:"yunKp,omitempty" xml:"yunKp,omitempty"`
}

func (s GetSubStatusHistoryShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSubStatusHistoryShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetSubStatusHistoryShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetSubStatusHistoryShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetSubStatusHistoryShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetSubStatusHistoryShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *GetSubStatusHistoryShrinkRequest) GetH() *string {
	return s.H
}

func (s *GetSubStatusHistoryShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetSubStatusHistoryShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetSubStatusHistoryShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *GetSubStatusHistoryShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *GetSubStatusHistoryShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetSubStatusHistoryShrinkRequest) SetAccessId(v string) *GetSubStatusHistoryShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetAccessKey(v string) *GetSubStatusHistoryShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetAuthType(v string) *GetSubStatusHistoryShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetExtendParamsShrink(v string) *GetSubStatusHistoryShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetH(v string) *GetSubStatusHistoryShrinkRequest {
	s.H = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetInstanceId(v string) *GetSubStatusHistoryShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetProjectName(v string) *GetSubStatusHistoryShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetSubkeysShrink(v string) *GetSubStatusHistoryShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetToken(v string) *GetSubStatusHistoryShrinkRequest {
	s.Token = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) SetYunKp(v string) *GetSubStatusHistoryShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *GetSubStatusHistoryShrinkRequest) Validate() error {
	return dara.Validate(s)
}
