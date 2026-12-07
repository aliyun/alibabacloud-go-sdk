// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMessageInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *MessageInfoRequest
	GetAccessId() *string
	SetAccessKey(v string) *MessageInfoRequest
	GetAccessKey() *string
	SetAuthType(v string) *MessageInfoRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *MessageInfoRequest
	GetExtendParams() map[string]*string
	SetH(v string) *MessageInfoRequest
	GetH() *string
	SetInstanceId(v string) *MessageInfoRequest
	GetInstanceId() *string
	SetProjectName(v string) *MessageInfoRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *MessageInfoRequest
	GetSubkeys() []*string
	SetToken(v string) *MessageInfoRequest
	GetToken() *string
	SetYunKp(v string) *MessageInfoRequest
	GetYunKp() *string
}

type MessageInfoRequest struct {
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
	ExtendParams map[string]*string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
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
	Subkeys []*string `json:"subkeys,omitempty" xml:"subkeys,omitempty" type:"Repeated"`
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

func (s MessageInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s MessageInfoRequest) GoString() string {
	return s.String()
}

func (s *MessageInfoRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *MessageInfoRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *MessageInfoRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *MessageInfoRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *MessageInfoRequest) GetH() *string {
	return s.H
}

func (s *MessageInfoRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *MessageInfoRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *MessageInfoRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *MessageInfoRequest) GetToken() *string {
	return s.Token
}

func (s *MessageInfoRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *MessageInfoRequest) SetAccessId(v string) *MessageInfoRequest {
	s.AccessId = &v
	return s
}

func (s *MessageInfoRequest) SetAccessKey(v string) *MessageInfoRequest {
	s.AccessKey = &v
	return s
}

func (s *MessageInfoRequest) SetAuthType(v string) *MessageInfoRequest {
	s.AuthType = &v
	return s
}

func (s *MessageInfoRequest) SetExtendParams(v map[string]*string) *MessageInfoRequest {
	s.ExtendParams = v
	return s
}

func (s *MessageInfoRequest) SetH(v string) *MessageInfoRequest {
	s.H = &v
	return s
}

func (s *MessageInfoRequest) SetInstanceId(v string) *MessageInfoRequest {
	s.InstanceId = &v
	return s
}

func (s *MessageInfoRequest) SetProjectName(v string) *MessageInfoRequest {
	s.ProjectName = &v
	return s
}

func (s *MessageInfoRequest) SetSubkeys(v []*string) *MessageInfoRequest {
	s.Subkeys = v
	return s
}

func (s *MessageInfoRequest) SetToken(v string) *MessageInfoRequest {
	s.Token = &v
	return s
}

func (s *MessageInfoRequest) SetYunKp(v string) *MessageInfoRequest {
	s.YunKp = &v
	return s
}

func (s *MessageInfoRequest) Validate() error {
	return dara.Validate(s)
}
