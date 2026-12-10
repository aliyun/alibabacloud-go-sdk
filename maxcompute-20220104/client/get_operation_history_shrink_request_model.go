// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOperationHistoryShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetOperationHistoryShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetOperationHistoryShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetOperationHistoryShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *GetOperationHistoryShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *GetOperationHistoryShrinkRequest
	GetH() *string
	SetInstanceId(v string) *GetOperationHistoryShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetOperationHistoryShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *GetOperationHistoryShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *GetOperationHistoryShrinkRequest
	GetToken() *string
	SetYunKp(v string) *GetOperationHistoryShrinkRequest
	GetYunKp() *string
}

type GetOperationHistoryShrinkRequest struct {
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
	// The extended query parameters. Use a JSON object where both keys and values are strings. If omitted, it is processed as an empty object.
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

func (s GetOperationHistoryShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOperationHistoryShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetOperationHistoryShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetOperationHistoryShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetOperationHistoryShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetOperationHistoryShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *GetOperationHistoryShrinkRequest) GetH() *string {
	return s.H
}

func (s *GetOperationHistoryShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetOperationHistoryShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetOperationHistoryShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *GetOperationHistoryShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *GetOperationHistoryShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetOperationHistoryShrinkRequest) SetAccessId(v string) *GetOperationHistoryShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetAccessKey(v string) *GetOperationHistoryShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetAuthType(v string) *GetOperationHistoryShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetExtendParamsShrink(v string) *GetOperationHistoryShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetH(v string) *GetOperationHistoryShrinkRequest {
	s.H = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetInstanceId(v string) *GetOperationHistoryShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetProjectName(v string) *GetOperationHistoryShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetSubkeysShrink(v string) *GetOperationHistoryShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetToken(v string) *GetOperationHistoryShrinkRequest {
	s.Token = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) SetYunKp(v string) *GetOperationHistoryShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *GetOperationHistoryShrinkRequest) Validate() error {
	return dara.Validate(s)
}
