// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFuxiSensorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetFuxiSensorRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetFuxiSensorRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetFuxiSensorRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *GetFuxiSensorRequest
	GetExtendParams() map[string]*string
	SetH(v string) *GetFuxiSensorRequest
	GetH() *string
	SetInstanceId(v string) *GetFuxiSensorRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetFuxiSensorRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *GetFuxiSensorRequest
	GetSubkeys() []*string
	SetToken(v string) *GetFuxiSensorRequest
	GetToken() *string
	SetYunKp(v string) *GetFuxiSensorRequest
	GetYunKp() *string
}

type GetFuxiSensorRequest struct {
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
	ExtendParams map[string]*string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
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
	Subkeys []*string `json:"subkeys,omitempty" xml:"subkeys,omitempty" type:"Repeated"`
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

func (s GetFuxiSensorRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFuxiSensorRequest) GoString() string {
	return s.String()
}

func (s *GetFuxiSensorRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetFuxiSensorRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetFuxiSensorRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetFuxiSensorRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *GetFuxiSensorRequest) GetH() *string {
	return s.H
}

func (s *GetFuxiSensorRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetFuxiSensorRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetFuxiSensorRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *GetFuxiSensorRequest) GetToken() *string {
	return s.Token
}

func (s *GetFuxiSensorRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetFuxiSensorRequest) SetAccessId(v string) *GetFuxiSensorRequest {
	s.AccessId = &v
	return s
}

func (s *GetFuxiSensorRequest) SetAccessKey(v string) *GetFuxiSensorRequest {
	s.AccessKey = &v
	return s
}

func (s *GetFuxiSensorRequest) SetAuthType(v string) *GetFuxiSensorRequest {
	s.AuthType = &v
	return s
}

func (s *GetFuxiSensorRequest) SetExtendParams(v map[string]*string) *GetFuxiSensorRequest {
	s.ExtendParams = v
	return s
}

func (s *GetFuxiSensorRequest) SetH(v string) *GetFuxiSensorRequest {
	s.H = &v
	return s
}

func (s *GetFuxiSensorRequest) SetInstanceId(v string) *GetFuxiSensorRequest {
	s.InstanceId = &v
	return s
}

func (s *GetFuxiSensorRequest) SetProjectName(v string) *GetFuxiSensorRequest {
	s.ProjectName = &v
	return s
}

func (s *GetFuxiSensorRequest) SetSubkeys(v []*string) *GetFuxiSensorRequest {
	s.Subkeys = v
	return s
}

func (s *GetFuxiSensorRequest) SetToken(v string) *GetFuxiSensorRequest {
	s.Token = &v
	return s
}

func (s *GetFuxiSensorRequest) SetYunKp(v string) *GetFuxiSensorRequest {
	s.YunKp = &v
	return s
}

func (s *GetFuxiSensorRequest) Validate() error {
	return dara.Validate(s)
}
