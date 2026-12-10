// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFuxiSensorShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetFuxiSensorShrinkRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetFuxiSensorShrinkRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetFuxiSensorShrinkRequest
	GetAuthType() *string
	SetExtendParamsShrink(v string) *GetFuxiSensorShrinkRequest
	GetExtendParamsShrink() *string
	SetH(v string) *GetFuxiSensorShrinkRequest
	GetH() *string
	SetInstanceId(v string) *GetFuxiSensorShrinkRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetFuxiSensorShrinkRequest
	GetProjectName() *string
	SetSubkeysShrink(v string) *GetFuxiSensorShrinkRequest
	GetSubkeysShrink() *string
	SetToken(v string) *GetFuxiSensorShrinkRequest
	GetToken() *string
	SetYunKp(v string) *GetFuxiSensorShrinkRequest
	GetYunKp() *string
}

type GetFuxiSensorShrinkRequest struct {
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
	// The legacy authentication parameter. This parameter can be omitted because the current operation uses the request identity to access the job instance.
	//
	// example:
	//
	// BEARER_TOKEN
	AuthType *string `json:"authType,omitempty" xml:"authType,omitempty"`
	// The query parameters. The value must include the log ID logId, the start time from, and the end time to. Time values are integer strings, and from must not be greater than to.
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
	// The instance ID is obtained from the path parameter instance. This query parameter can be omitted.
	//
	// example:
	//
	// 20261204000000000example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The project name is obtained from the path parameter project. This query parameter can be omitted.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The list of subkeys used by the selected LogView data items. If omitted, the value is an empty list.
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

func (s GetFuxiSensorShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFuxiSensorShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetFuxiSensorShrinkRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetFuxiSensorShrinkRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetFuxiSensorShrinkRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetFuxiSensorShrinkRequest) GetExtendParamsShrink() *string {
	return s.ExtendParamsShrink
}

func (s *GetFuxiSensorShrinkRequest) GetH() *string {
	return s.H
}

func (s *GetFuxiSensorShrinkRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetFuxiSensorShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetFuxiSensorShrinkRequest) GetSubkeysShrink() *string {
	return s.SubkeysShrink
}

func (s *GetFuxiSensorShrinkRequest) GetToken() *string {
	return s.Token
}

func (s *GetFuxiSensorShrinkRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetFuxiSensorShrinkRequest) SetAccessId(v string) *GetFuxiSensorShrinkRequest {
	s.AccessId = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetAccessKey(v string) *GetFuxiSensorShrinkRequest {
	s.AccessKey = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetAuthType(v string) *GetFuxiSensorShrinkRequest {
	s.AuthType = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetExtendParamsShrink(v string) *GetFuxiSensorShrinkRequest {
	s.ExtendParamsShrink = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetH(v string) *GetFuxiSensorShrinkRequest {
	s.H = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetInstanceId(v string) *GetFuxiSensorShrinkRequest {
	s.InstanceId = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetProjectName(v string) *GetFuxiSensorShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetSubkeysShrink(v string) *GetFuxiSensorShrinkRequest {
	s.SubkeysShrink = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetToken(v string) *GetFuxiSensorShrinkRequest {
	s.Token = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) SetYunKp(v string) *GetFuxiSensorShrinkRequest {
	s.YunKp = &v
	return s
}

func (s *GetFuxiSensorShrinkRequest) Validate() error {
	return dara.Validate(s)
}
