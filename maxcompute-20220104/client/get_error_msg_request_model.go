// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetErrorMsgRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetErrorMsgRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetErrorMsgRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetErrorMsgRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *GetErrorMsgRequest
	GetExtendParams() map[string]*string
	SetH(v string) *GetErrorMsgRequest
	GetH() *string
	SetInstanceId(v string) *GetErrorMsgRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetErrorMsgRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *GetErrorMsgRequest
	GetSubkeys() []*string
	SetToken(v string) *GetErrorMsgRequest
	GetToken() *string
	SetYunKp(v string) *GetErrorMsgRequest
	GetYunKp() *string
}

type GetErrorMsgRequest struct {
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
	ExtendParams map[string]*string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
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

func (s GetErrorMsgRequest) String() string {
	return dara.Prettify(s)
}

func (s GetErrorMsgRequest) GoString() string {
	return s.String()
}

func (s *GetErrorMsgRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetErrorMsgRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetErrorMsgRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetErrorMsgRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *GetErrorMsgRequest) GetH() *string {
	return s.H
}

func (s *GetErrorMsgRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetErrorMsgRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetErrorMsgRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *GetErrorMsgRequest) GetToken() *string {
	return s.Token
}

func (s *GetErrorMsgRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetErrorMsgRequest) SetAccessId(v string) *GetErrorMsgRequest {
	s.AccessId = &v
	return s
}

func (s *GetErrorMsgRequest) SetAccessKey(v string) *GetErrorMsgRequest {
	s.AccessKey = &v
	return s
}

func (s *GetErrorMsgRequest) SetAuthType(v string) *GetErrorMsgRequest {
	s.AuthType = &v
	return s
}

func (s *GetErrorMsgRequest) SetExtendParams(v map[string]*string) *GetErrorMsgRequest {
	s.ExtendParams = v
	return s
}

func (s *GetErrorMsgRequest) SetH(v string) *GetErrorMsgRequest {
	s.H = &v
	return s
}

func (s *GetErrorMsgRequest) SetInstanceId(v string) *GetErrorMsgRequest {
	s.InstanceId = &v
	return s
}

func (s *GetErrorMsgRequest) SetProjectName(v string) *GetErrorMsgRequest {
	s.ProjectName = &v
	return s
}

func (s *GetErrorMsgRequest) SetSubkeys(v []*string) *GetErrorMsgRequest {
	s.Subkeys = v
	return s
}

func (s *GetErrorMsgRequest) SetToken(v string) *GetErrorMsgRequest {
	s.Token = &v
	return s
}

func (s *GetErrorMsgRequest) SetYunKp(v string) *GetErrorMsgRequest {
	s.YunKp = &v
	return s
}

func (s *GetErrorMsgRequest) Validate() error {
	return dara.Validate(s)
}
