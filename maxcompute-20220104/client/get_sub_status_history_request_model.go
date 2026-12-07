// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubStatusHistoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetSubStatusHistoryRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetSubStatusHistoryRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetSubStatusHistoryRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *GetSubStatusHistoryRequest
	GetExtendParams() map[string]*string
	SetH(v string) *GetSubStatusHistoryRequest
	GetH() *string
	SetInstanceId(v string) *GetSubStatusHistoryRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetSubStatusHistoryRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *GetSubStatusHistoryRequest
	GetSubkeys() []*string
	SetToken(v string) *GetSubStatusHistoryRequest
	GetToken() *string
	SetYunKp(v string) *GetSubStatusHistoryRequest
	GetYunKp() *string
}

type GetSubStatusHistoryRequest struct {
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
	ExtendParams map[string]*string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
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
	Subkeys []*string `json:"subkeys,omitempty" xml:"subkeys,omitempty" type:"Repeated"`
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

func (s GetSubStatusHistoryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSubStatusHistoryRequest) GoString() string {
	return s.String()
}

func (s *GetSubStatusHistoryRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetSubStatusHistoryRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetSubStatusHistoryRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetSubStatusHistoryRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *GetSubStatusHistoryRequest) GetH() *string {
	return s.H
}

func (s *GetSubStatusHistoryRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetSubStatusHistoryRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetSubStatusHistoryRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *GetSubStatusHistoryRequest) GetToken() *string {
	return s.Token
}

func (s *GetSubStatusHistoryRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetSubStatusHistoryRequest) SetAccessId(v string) *GetSubStatusHistoryRequest {
	s.AccessId = &v
	return s
}

func (s *GetSubStatusHistoryRequest) SetAccessKey(v string) *GetSubStatusHistoryRequest {
	s.AccessKey = &v
	return s
}

func (s *GetSubStatusHistoryRequest) SetAuthType(v string) *GetSubStatusHistoryRequest {
	s.AuthType = &v
	return s
}

func (s *GetSubStatusHistoryRequest) SetExtendParams(v map[string]*string) *GetSubStatusHistoryRequest {
	s.ExtendParams = v
	return s
}

func (s *GetSubStatusHistoryRequest) SetH(v string) *GetSubStatusHistoryRequest {
	s.H = &v
	return s
}

func (s *GetSubStatusHistoryRequest) SetInstanceId(v string) *GetSubStatusHistoryRequest {
	s.InstanceId = &v
	return s
}

func (s *GetSubStatusHistoryRequest) SetProjectName(v string) *GetSubStatusHistoryRequest {
	s.ProjectName = &v
	return s
}

func (s *GetSubStatusHistoryRequest) SetSubkeys(v []*string) *GetSubStatusHistoryRequest {
	s.Subkeys = v
	return s
}

func (s *GetSubStatusHistoryRequest) SetToken(v string) *GetSubStatusHistoryRequest {
	s.Token = &v
	return s
}

func (s *GetSubStatusHistoryRequest) SetYunKp(v string) *GetSubStatusHistoryRequest {
	s.YunKp = &v
	return s
}

func (s *GetSubStatusHistoryRequest) Validate() error {
	return dara.Validate(s)
}
