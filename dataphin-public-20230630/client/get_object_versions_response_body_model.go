// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetObjectVersionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetObjectVersionsResponseBody
	GetCode() *string
	SetData(v []*GetObjectVersionsResponseBodyData) *GetObjectVersionsResponseBody
	GetData() []*GetObjectVersionsResponseBodyData
	SetHttpStatusCode(v int32) *GetObjectVersionsResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetObjectVersionsResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetObjectVersionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetObjectVersionsResponseBody
	GetSuccess() *bool
}

type GetObjectVersionsResponseBody struct {
	// The error code. A value of OK indicates that the request is successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The version list.
	Data []*GetObjectVersionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The HTTP status code returned by the backend.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetObjectVersionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetObjectVersionsResponseBody) GoString() string {
	return s.String()
}

func (s *GetObjectVersionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetObjectVersionsResponseBody) GetData() []*GetObjectVersionsResponseBodyData {
	return s.Data
}

func (s *GetObjectVersionsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetObjectVersionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetObjectVersionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetObjectVersionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetObjectVersionsResponseBody) SetCode(v string) *GetObjectVersionsResponseBody {
	s.Code = &v
	return s
}

func (s *GetObjectVersionsResponseBody) SetData(v []*GetObjectVersionsResponseBodyData) *GetObjectVersionsResponseBody {
	s.Data = v
	return s
}

func (s *GetObjectVersionsResponseBody) SetHttpStatusCode(v int32) *GetObjectVersionsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetObjectVersionsResponseBody) SetMessage(v string) *GetObjectVersionsResponseBody {
	s.Message = &v
	return s
}

func (s *GetObjectVersionsResponseBody) SetRequestId(v string) *GetObjectVersionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetObjectVersionsResponseBody) SetSuccess(v bool) *GetObjectVersionsResponseBody {
	s.Success = &v
	return s
}

func (s *GetObjectVersionsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetObjectVersionsResponseBodyData struct {
	// The version comment.
	//
	// example:
	//
	// Supplement payment criteria
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// Indicates whether the version is published.
	//
	// example:
	//
	// true
	ExistPublished *bool `json:"ExistPublished,omitempty" xml:"ExistPublished,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-18 10:00:00
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The last modification time.
	//
	// example:
	//
	// 2026-12-18 10:15:00
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The version record ID.
	//
	// example:
	//
	// 902
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the object to which the version belongs.
	//
	// example:
	//
	// 223528
	ModelId *int64 `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The object type.
	//
	// example:
	//
	// ATOM_INDEX
	OneDataType *string `json:"OneDataType,omitempty" xml:"OneDataType,omitempty"`
	// The ID of the tenant to which the object belongs.
	//
	// example:
	//
	// 10001
	TenantId *int64 `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The ID of the version operator.
	//
	// example:
	//
	// 10001
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The name of the version operator.
	//
	// example:
	//
	// Sample user
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
	// The object version number.
	//
	// example:
	//
	// 1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetObjectVersionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetObjectVersionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetObjectVersionsResponseBodyData) GetComment() *string {
	return s.Comment
}

func (s *GetObjectVersionsResponseBodyData) GetExistPublished() *bool {
	return s.ExistPublished
}

func (s *GetObjectVersionsResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *GetObjectVersionsResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *GetObjectVersionsResponseBodyData) GetId() *int64 {
	return s.Id
}

func (s *GetObjectVersionsResponseBodyData) GetModelId() *int64 {
	return s.ModelId
}

func (s *GetObjectVersionsResponseBodyData) GetOneDataType() *string {
	return s.OneDataType
}

func (s *GetObjectVersionsResponseBodyData) GetTenantId() *int64 {
	return s.TenantId
}

func (s *GetObjectVersionsResponseBodyData) GetUserId() *string {
	return s.UserId
}

func (s *GetObjectVersionsResponseBodyData) GetUserName() *string {
	return s.UserName
}

func (s *GetObjectVersionsResponseBodyData) GetVersion() *string {
	return s.Version
}

func (s *GetObjectVersionsResponseBodyData) SetComment(v string) *GetObjectVersionsResponseBodyData {
	s.Comment = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetExistPublished(v bool) *GetObjectVersionsResponseBodyData {
	s.ExistPublished = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetGmtCreate(v string) *GetObjectVersionsResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetGmtModified(v string) *GetObjectVersionsResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetId(v int64) *GetObjectVersionsResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetModelId(v int64) *GetObjectVersionsResponseBodyData {
	s.ModelId = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetOneDataType(v string) *GetObjectVersionsResponseBodyData {
	s.OneDataType = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetTenantId(v int64) *GetObjectVersionsResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetUserId(v string) *GetObjectVersionsResponseBodyData {
	s.UserId = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetUserName(v string) *GetObjectVersionsResponseBodyData {
	s.UserName = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) SetVersion(v string) *GetObjectVersionsResponseBodyData {
	s.Version = &v
	return s
}

func (s *GetObjectVersionsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
