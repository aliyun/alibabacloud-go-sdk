// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTaskTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetTaskTypeRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetTaskTypeRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetTaskTypeRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *GetTaskTypeRequest
	GetExtendParams() map[string]*string
	SetH(v string) *GetTaskTypeRequest
	GetH() *string
	SetInstanceId(v string) *GetTaskTypeRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetTaskTypeRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *GetTaskTypeRequest
	GetSubkeys() []*string
	SetToken(v string) *GetTaskTypeRequest
	GetToken() *string
	SetYunKp(v string) *GetTaskTypeRequest
	GetYunKp() *string
}

type GetTaskTypeRequest struct {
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
	ExtendParams map[string]*string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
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

func (s GetTaskTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTaskTypeRequest) GoString() string {
	return s.String()
}

func (s *GetTaskTypeRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetTaskTypeRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetTaskTypeRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetTaskTypeRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *GetTaskTypeRequest) GetH() *string {
	return s.H
}

func (s *GetTaskTypeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetTaskTypeRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetTaskTypeRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *GetTaskTypeRequest) GetToken() *string {
	return s.Token
}

func (s *GetTaskTypeRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetTaskTypeRequest) SetAccessId(v string) *GetTaskTypeRequest {
	s.AccessId = &v
	return s
}

func (s *GetTaskTypeRequest) SetAccessKey(v string) *GetTaskTypeRequest {
	s.AccessKey = &v
	return s
}

func (s *GetTaskTypeRequest) SetAuthType(v string) *GetTaskTypeRequest {
	s.AuthType = &v
	return s
}

func (s *GetTaskTypeRequest) SetExtendParams(v map[string]*string) *GetTaskTypeRequest {
	s.ExtendParams = v
	return s
}

func (s *GetTaskTypeRequest) SetH(v string) *GetTaskTypeRequest {
	s.H = &v
	return s
}

func (s *GetTaskTypeRequest) SetInstanceId(v string) *GetTaskTypeRequest {
	s.InstanceId = &v
	return s
}

func (s *GetTaskTypeRequest) SetProjectName(v string) *GetTaskTypeRequest {
	s.ProjectName = &v
	return s
}

func (s *GetTaskTypeRequest) SetSubkeys(v []*string) *GetTaskTypeRequest {
	s.Subkeys = v
	return s
}

func (s *GetTaskTypeRequest) SetToken(v string) *GetTaskTypeRequest {
	s.Token = &v
	return s
}

func (s *GetTaskTypeRequest) SetYunKp(v string) *GetTaskTypeRequest {
	s.YunKp = &v
	return s
}

func (s *GetTaskTypeRequest) Validate() error {
	return dara.Validate(s)
}
