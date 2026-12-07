// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMatrixByParserTypeAndIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessId(v string) *GetMatrixByParserTypeAndIdRequest
	GetAccessId() *string
	SetAccessKey(v string) *GetMatrixByParserTypeAndIdRequest
	GetAccessKey() *string
	SetAuthType(v string) *GetMatrixByParserTypeAndIdRequest
	GetAuthType() *string
	SetExtendParams(v map[string]*string) *GetMatrixByParserTypeAndIdRequest
	GetExtendParams() map[string]*string
	SetH(v string) *GetMatrixByParserTypeAndIdRequest
	GetH() *string
	SetInstanceId(v string) *GetMatrixByParserTypeAndIdRequest
	GetInstanceId() *string
	SetProjectName(v string) *GetMatrixByParserTypeAndIdRequest
	GetProjectName() *string
	SetSubkeys(v []*string) *GetMatrixByParserTypeAndIdRequest
	GetSubkeys() []*string
	SetToken(v string) *GetMatrixByParserTypeAndIdRequest
	GetToken() *string
	SetYunKp(v string) *GetMatrixByParserTypeAndIdRequest
	GetYunKp() *string
}

type GetMatrixByParserTypeAndIdRequest struct {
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
	ExtendParams map[string]*string `json:"extendParams,omitempty" xml:"extendParams,omitempty"`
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
	Subkeys []*string `json:"subkeys,omitempty" xml:"subkeys,omitempty" type:"Repeated"`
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

func (s GetMatrixByParserTypeAndIdRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMatrixByParserTypeAndIdRequest) GoString() string {
	return s.String()
}

func (s *GetMatrixByParserTypeAndIdRequest) GetAccessId() *string {
	return s.AccessId
}

func (s *GetMatrixByParserTypeAndIdRequest) GetAccessKey() *string {
	return s.AccessKey
}

func (s *GetMatrixByParserTypeAndIdRequest) GetAuthType() *string {
	return s.AuthType
}

func (s *GetMatrixByParserTypeAndIdRequest) GetExtendParams() map[string]*string {
	return s.ExtendParams
}

func (s *GetMatrixByParserTypeAndIdRequest) GetH() *string {
	return s.H
}

func (s *GetMatrixByParserTypeAndIdRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetMatrixByParserTypeAndIdRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetMatrixByParserTypeAndIdRequest) GetSubkeys() []*string {
	return s.Subkeys
}

func (s *GetMatrixByParserTypeAndIdRequest) GetToken() *string {
	return s.Token
}

func (s *GetMatrixByParserTypeAndIdRequest) GetYunKp() *string {
	return s.YunKp
}

func (s *GetMatrixByParserTypeAndIdRequest) SetAccessId(v string) *GetMatrixByParserTypeAndIdRequest {
	s.AccessId = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetAccessKey(v string) *GetMatrixByParserTypeAndIdRequest {
	s.AccessKey = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetAuthType(v string) *GetMatrixByParserTypeAndIdRequest {
	s.AuthType = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetExtendParams(v map[string]*string) *GetMatrixByParserTypeAndIdRequest {
	s.ExtendParams = v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetH(v string) *GetMatrixByParserTypeAndIdRequest {
	s.H = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetInstanceId(v string) *GetMatrixByParserTypeAndIdRequest {
	s.InstanceId = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetProjectName(v string) *GetMatrixByParserTypeAndIdRequest {
	s.ProjectName = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetSubkeys(v []*string) *GetMatrixByParserTypeAndIdRequest {
	s.Subkeys = v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetToken(v string) *GetMatrixByParserTypeAndIdRequest {
	s.Token = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) SetYunKp(v string) *GetMatrixByParserTypeAndIdRequest {
	s.YunKp = &v
	return s
}

func (s *GetMatrixByParserTypeAndIdRequest) Validate() error {
	return dara.Validate(s)
}
