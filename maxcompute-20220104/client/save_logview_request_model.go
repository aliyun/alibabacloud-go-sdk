// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveLogviewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *SaveLogviewRequest
	GetAccessId() *string
	SetAccessKey(v string) *SaveLogviewRequest
	GetAccessKey() *string
	SetAuthType(v string) *SaveLogviewRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *SaveLogviewRequest
	GetExtendParams() map[string]*string
	SetH(v string) *SaveLogviewRequest
	GetH() *string
	SetInstanceId(v string) *SaveLogviewRequest
	GetInstanceId() *string
	SetProjectName(v string) *SaveLogviewRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *SaveLogviewRequest
	GetSubkeys() []*string
	SetToken(v string) *SaveLogviewRequest
	GetToken() *string
	SetYunKp(v string) *SaveLogviewRequest
	GetYunKp() *string
}

type SaveLogviewRequest struct {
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
	ExtendParams map[string]*string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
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

func (s SaveLogviewRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveLogviewRequest) GoString() string {
	return s.String()
}

func (s *SaveLogviewRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *SaveLogviewRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *SaveLogviewRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *SaveLogviewRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *SaveLogviewRequest) GetH() *string {
	return s.H
}

func (s *SaveLogviewRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *SaveLogviewRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *SaveLogviewRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *SaveLogviewRequest) GetToken() *string {
	return s.Token
}

func (s *SaveLogviewRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *SaveLogviewRequest) SetAccessId(v string) *SaveLogviewRequest {
	s.AccessId = &v
	return s
}

func (s *SaveLogviewRequest) SetAccessKey(v string) *SaveLogviewRequest {
	s.AccessKey = &v
	return s
}

func (s *SaveLogviewRequest) SetAuthType(v string) *SaveLogviewRequest {
	s.AuthType = &v
	return s
}

func (s *SaveLogviewRequest) SetExtendParams(v map[string]*string) *SaveLogviewRequest {
	s.ExtendParams = v
	return s
}

func (s *SaveLogviewRequest) SetH(v string) *SaveLogviewRequest {
	s.H = &v
	return s
}

func (s *SaveLogviewRequest) SetInstanceId(v string) *SaveLogviewRequest {
	s.InstanceId = &v
	return s
}

func (s *SaveLogviewRequest) SetProjectName(v string) *SaveLogviewRequest {
	s.ProjectName = &v
	return s
}

func (s *SaveLogviewRequest) SetSubkeys(v []*string) *SaveLogviewRequest {
	s.Subkeys = v
	return s
}

func (s *SaveLogviewRequest) SetToken(v string) *SaveLogviewRequest {
	s.Token = &v
	return s
}

func (s *SaveLogviewRequest) SetYunKp(v string) *SaveLogviewRequest {
	s.YunKp = &v
	return s
}

func (s *SaveLogviewRequest) Validate() error {
	return dara.Validate(s)
}
