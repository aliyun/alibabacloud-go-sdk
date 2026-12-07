// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveLogviewShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *SaveLogviewShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *SaveLogviewShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *SaveLogviewShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *SaveLogviewShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *SaveLogviewShrinkRequest
	GetH() *string
	SetInstanceId(v string) *SaveLogviewShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *SaveLogviewShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *SaveLogviewShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *SaveLogviewShrinkRequest
	GetToken() *string
	SetYunKp(v string) *SaveLogviewShrinkRequest
	GetYunKp() *string
}

type SaveLogviewShrinkRequest struct {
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
	// The legacy authentication parameter. You can omit this parameter because the current operation uses the request identity to access the job instance.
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
	// The instance ID. You can omit this query parameter because the value is obtained from the instance path parameter.
	//
	// example:
	//
	// 20261204000000000example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The project name. You can omit this query parameter because the value is obtained from the project path parameter.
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

func (s SaveLogviewShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveLogviewShrinkRequest) GoString() string {
	return s.String()
}

func (s *SaveLogviewShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *SaveLogviewShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *SaveLogviewShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *SaveLogviewShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *SaveLogviewShrinkRequest) GetH() *string {
	return s.H
}

func (s *SaveLogviewShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SaveLogviewShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *SaveLogviewShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *SaveLogviewShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *SaveLogviewShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *SaveLogviewShrinkRequest) SetAccessId(v string) *SaveLogviewShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetAccessKey(v string) *SaveLogviewShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetAuthType(v string) *SaveLogviewShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetExtendParamsShrink(v string) *SaveLogviewShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetH(v string) *SaveLogviewShrinkRequest {
	s.H = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetInstanceId(v string) *SaveLogviewShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetProjectName(v string) *SaveLogviewShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetSubkeysShrink(v string) *SaveLogviewShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetToken(v string) *SaveLogviewShrinkRequest {
	s.Token = &v
	return s
}

func (s *SaveLogviewShrinkRequest) SetYunKp(v string) *SaveLogviewShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *SaveLogviewShrinkRequest) Validate() error {
	return dara.Validate(s)
}
