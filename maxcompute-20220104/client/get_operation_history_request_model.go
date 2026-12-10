// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOperationHistoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetOperationHistoryRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetOperationHistoryRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetOperationHistoryRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *GetOperationHistoryRequest
	GetExtendParams() map[string]*string
	SetH(v string) *GetOperationHistoryRequest
	GetH() *string
	SetInstanceId(v string) *GetOperationHistoryRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetOperationHistoryRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *GetOperationHistoryRequest
	GetSubkeys() []*string
	SetToken(v string) *GetOperationHistoryRequest
	GetToken() *string
	SetYunKp(v string) *GetOperationHistoryRequest
	GetYunKp() *string
}

type GetOperationHistoryRequest struct {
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
	// The legacy account identifier. You can omit this parameter because the current operation uses the request identity.
	//
	// example:
	//
	// yunKp
	YunKp *string `json:"yunKp,omitempty" xml:"yunKp,omitempty"`
}

func (s GetOperationHistoryRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOperationHistoryRequest) GoString() string {
	return s.String()
}

func (s *GetOperationHistoryRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetOperationHistoryRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetOperationHistoryRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetOperationHistoryRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *GetOperationHistoryRequest) GetH() *string {
	return s.H
}

func (s *GetOperationHistoryRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetOperationHistoryRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetOperationHistoryRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *GetOperationHistoryRequest) GetToken() *string {
	return s.Token
}

func (s *GetOperationHistoryRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetOperationHistoryRequest) SetAccessId(v string) *GetOperationHistoryRequest {
	s.AccessId = &v
	return s
}

func (s *GetOperationHistoryRequest) SetAccessKey(v string) *GetOperationHistoryRequest {
	s.AccessKey = &v
	return s
}

func (s *GetOperationHistoryRequest) SetAuthType(v string) *GetOperationHistoryRequest {
	s.AuthType = &v
	return s
}

func (s *GetOperationHistoryRequest) SetExtendParams(v map[string]*string) *GetOperationHistoryRequest {
	s.ExtendParams = v
	return s
}

func (s *GetOperationHistoryRequest) SetH(v string) *GetOperationHistoryRequest {
	s.H = &v
	return s
}

func (s *GetOperationHistoryRequest) SetInstanceId(v string) *GetOperationHistoryRequest {
	s.InstanceId = &v
	return s
}

func (s *GetOperationHistoryRequest) SetProjectName(v string) *GetOperationHistoryRequest {
	s.ProjectName = &v
	return s
}

func (s *GetOperationHistoryRequest) SetSubkeys(v []*string) *GetOperationHistoryRequest {
	s.Subkeys = v
	return s
}

func (s *GetOperationHistoryRequest) SetToken(v string) *GetOperationHistoryRequest {
	s.Token = &v
	return s
}

func (s *GetOperationHistoryRequest) SetYunKp(v string) *GetOperationHistoryRequest {
	s.YunKp = &v
	return s
}

func (s *GetOperationHistoryRequest) Validate() error {
	return dara.Validate(s)
}
