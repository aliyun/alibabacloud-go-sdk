// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTaskTypeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetTaskTypeShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetTaskTypeShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetTaskTypeShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *GetTaskTypeShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *GetTaskTypeShrinkRequest
	GetH() *string
	SetInstanceId(v string) *GetTaskTypeShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetTaskTypeShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *GetTaskTypeShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *GetTaskTypeShrinkRequest
	GetToken() *string
	SetYunKp(v string) *GetTaskTypeShrinkRequest
	GetYunKp() *string
}

type GetTaskTypeShrinkRequest struct {
	// The legacy authentication parameter. You do not need to provide an AccessKey ID in this field for the current operation.
	//
	// example:
	//
	// accessId
	AccessId *string `json:"accessId,omitempty" xml:"accessId,omitempty"`
	// The legacy authentication parameter. You do not need to provide an AccessKey Secret in this field for the current operation.
	//
	// example:
	//
	// accessKey
	AccessKey *string `json:"accessKey,omitempty" xml:"accessKey,omitempty"`
	// The legacy authentication parameter. This parameter can be omitted because the current operation uses the request identity to access the job instance.
	//
	// example:
	//
	// BEARER_TOKEN
	AuthType *string `json:"authType,omitempty" xml:"authType,omitempty"`
	// The extended query parameters. Use a JSON object where both keys and values are strings. If omitted, an empty object is used.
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
	// The instance ID is obtained from the instance path parameter. You can omit this query parameter.
	//
	// example:
	//
	// 20261204000000000example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The project name is obtained from the project path parameter. You can omit this query parameter.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The list of subkeys used by the selected LogView data items. If omitted, an empty list is used.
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
	// The legacy account identifier. This parameter can be omitted because the current operation uses the request identity.
	//
	// example:
	//
	// yunKp
	YunKp *string `json:"yunKp,omitempty" xml:"yunKp,omitempty"`
}

func (s GetTaskTypeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTaskTypeShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetTaskTypeShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetTaskTypeShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetTaskTypeShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetTaskTypeShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *GetTaskTypeShrinkRequest) GetH() *string {
	return s.H
}

func (s *GetTaskTypeShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetTaskTypeShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetTaskTypeShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *GetTaskTypeShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *GetTaskTypeShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetTaskTypeShrinkRequest) SetAccessId(v string) *GetTaskTypeShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetAccessKey(v string) *GetTaskTypeShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetAuthType(v string) *GetTaskTypeShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetExtendParamsShrink(v string) *GetTaskTypeShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetH(v string) *GetTaskTypeShrinkRequest {
	s.H = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetInstanceId(v string) *GetTaskTypeShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetProjectName(v string) *GetTaskTypeShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetSubkeysShrink(v string) *GetTaskTypeShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetToken(v string) *GetTaskTypeShrinkRequest {
	s.Token = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) SetYunKp(v string) *GetTaskTypeShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *GetTaskTypeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
