// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetErrorMsgShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetErrorMsgShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetErrorMsgShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetErrorMsgShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *GetErrorMsgShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *GetErrorMsgShrinkRequest
	GetH() *string
	SetInstanceId(v string) *GetErrorMsgShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetErrorMsgShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *GetErrorMsgShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *GetErrorMsgShrinkRequest
	GetToken() *string
	SetYunKp(v string) *GetErrorMsgShrinkRequest
	GetYunKp() *string
}

type GetErrorMsgShrinkRequest struct {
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
	// The job parsing parameters. You can set the type parameter to sqlrt or maxframe_create_session. By default, the SQL job parser is used.
	//
	// example:
	//
	// {"type":"sqlrt"}
	ExtendParamsShrink *string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
	// The MaxCompute endpoint.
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
	// The legacy account identifier. You can omit this parameter because the current operation uses the request identity.
	//
	// example:
	//
	// yunKp
	YunKp *string `json:"yunKp,omitempty" xml:"yunKp,omitempty"`
}

func (s GetErrorMsgShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetErrorMsgShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetErrorMsgShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetErrorMsgShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetErrorMsgShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetErrorMsgShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *GetErrorMsgShrinkRequest) GetH() *string {
	return s.H
}

func (s *GetErrorMsgShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetErrorMsgShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetErrorMsgShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *GetErrorMsgShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *GetErrorMsgShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetErrorMsgShrinkRequest) SetAccessId(v string) *GetErrorMsgShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetAccessKey(v string) *GetErrorMsgShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetAuthType(v string) *GetErrorMsgShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetExtendParamsShrink(v string) *GetErrorMsgShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetH(v string) *GetErrorMsgShrinkRequest {
	s.H = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetInstanceId(v string) *GetErrorMsgShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetProjectName(v string) *GetErrorMsgShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetSubkeysShrink(v string) *GetErrorMsgShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetToken(v string) *GetErrorMsgShrinkRequest {
	s.Token = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) SetYunKp(v string) *GetErrorMsgShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *GetErrorMsgShrinkRequest) Validate() error {
	return dara.Validate(s)
}
