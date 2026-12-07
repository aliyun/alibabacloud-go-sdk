// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMatrixByParserTypeAndIdShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetH() *string
	SetInstanceId(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetToken() *string
	SetYunKp(v string) *GetMatrixByParserTypeAndIdShrinkRequest
	GetYunKp() *string
}

type GetMatrixByParserTypeAndIdShrinkRequest struct {
	// The legacy authentication parameter. You do not need to specify an AccessKey ID in this field for the current operation.
	//
	// example:
	//
	// accessId
	AccessId *string `json:"accessId,omitempty" xml:"accessId,omitempty"`
	// The legacy authentication parameter. You do not need to specify an AccessKey secret in this field for the current operation.
	//
	// example:
	//
	// accessKey
	AccessKey *string `json:"accessKey,omitempty" xml:"accessKey,omitempty"`
	// The legacy authentication parameter. This parameter is optional because the current operation uses the request identity to access the job instance.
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
	// The instance ID. This query parameter is optional because the value is obtained from the instance path parameter.
	//
	// example:
	//
	// 20261204000000000example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The project name. This query parameter is optional because the value is obtained from the project path parameter.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The list of subkeys used by the selected LogView data item. If omitted, an empty list is used.
	//
	// example:
	//
	// []
	SubkeysShrink *string `json:"subkeys,omitempty" xml:"subkeys,omitempty"`
	// The legacy authentication parameter. You do not need to specify a token in this field for the current operation.
	//
	// example:
	//
	// token
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
	// The legacy account identifier. This parameter is optional because the current operation uses the request identity.
	//
	// example:
	//
	// yunKp
	YunKp *string `json:"yunKp,omitempty" xml:"yunKp,omitempty"`
}

func (s GetMatrixByParserTypeAndIdShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMatrixByParserTypeAndIdShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetH() *string {
	return s.H
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetAccessId(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetAccessKey(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetAuthType(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetExtendParamsShrink(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetH(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.H = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetInstanceId(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetProjectName(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetSubkeysShrink(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetToken(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.Token = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) SetYunKp(v string) *GetMatrixByParserTypeAndIdShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdShrinkRequest) Validate() error {
	return dara.Validate(s)
}
