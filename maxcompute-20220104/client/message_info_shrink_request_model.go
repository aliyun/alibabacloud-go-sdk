// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMessageInfoShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *MessageInfoShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *MessageInfoShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *MessageInfoShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *MessageInfoShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *MessageInfoShrinkRequest
	GetH() *string
	SetInstanceId(v string) *MessageInfoShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *MessageInfoShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *MessageInfoShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *MessageInfoShrinkRequest
	GetToken() *string
	SetYunKp(v string) *MessageInfoShrinkRequest
	GetYunKp() *string
}

type MessageInfoShrinkRequest struct {
	// The legacy authentication parameter. You do not need to provide an AccessKey ID in this field for the current API operation.
	//
	// example:
	//
	// accessId
	AccessId *string `json:"accessId,omitempty" xml:"accessId,omitempty"`
	// The legacy authentication parameter. You do not need to provide an AccessKey Secret in this field for the current API operation.
	//
	// example:
	//
	// accessKey
	AccessKey *string `json:"accessKey,omitempty" xml:"accessKey,omitempty"`
	// The legacy authentication parameter. This parameter is optional because the current API operation uses the request identity to access the job instance.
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
	// The instance ID, which is obtained from the instance path parameter. This query parameter is optional.
	//
	// example:
	//
	// 20261204000000000example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The project name, which is obtained from the project path parameter. This query parameter is optional.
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
	// The legacy authentication parameter. You do not need to provide a token in this field for the current API operation.
	//
	// example:
	//
	// token
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
	// The legacy account identifier. This parameter is optional because the current API operation uses the request identity.
	//
	// example:
	//
	// yunKp
	YunKp *string `json:"yunKp,omitempty" xml:"yunKp,omitempty"`
}

func (s MessageInfoShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s MessageInfoShrinkRequest) GoString() string {
	return s.String()
}

func (s *MessageInfoShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *MessageInfoShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *MessageInfoShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *MessageInfoShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *MessageInfoShrinkRequest) GetH() *string {
	return s.H
}

func (s *MessageInfoShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *MessageInfoShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *MessageInfoShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *MessageInfoShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *MessageInfoShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *MessageInfoShrinkRequest) SetAccessId(v string) *MessageInfoShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetAccessKey(v string) *MessageInfoShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetAuthType(v string) *MessageInfoShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetExtendParamsShrink(v string) *MessageInfoShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetH(v string) *MessageInfoShrinkRequest {
	s.H = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetInstanceId(v string) *MessageInfoShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetProjectName(v string) *MessageInfoShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetSubkeysShrink(v string) *MessageInfoShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetToken(v string) *MessageInfoShrinkRequest {
	s.Token = &v
	return s
}

func (s *MessageInfoShrinkRequest) SetYunKp(v string) *MessageInfoShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *MessageInfoShrinkRequest) Validate() error {
	return dara.Validate(s)
}
