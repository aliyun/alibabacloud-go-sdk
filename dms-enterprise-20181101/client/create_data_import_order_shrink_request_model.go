// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataImportOrderShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttachmentKey(v string) *CreateDataImportOrderShrinkRequest
	GetAttachmentKey() *string
	SetComment(v string) *CreateDataImportOrderShrinkRequest
	GetComment() *string
	SetParamShrink(v string) *CreateDataImportOrderShrinkRequest
	GetParamShrink() *string
	SetRealLoginUserUid(v string) *CreateDataImportOrderShrinkRequest
	GetRealLoginUserUid() *string
	SetRelatedUserListShrink(v string) *CreateDataImportOrderShrinkRequest
	GetRelatedUserListShrink() *string
	SetTid(v int64) *CreateDataImportOrderShrinkRequest
	GetTid() *int64
}

type CreateDataImportOrderShrinkRequest struct {
	// The attachment key of the ticket, which is used to supplement the ticket information. You can call the [GetUserUploadFileJob](https://help.aliyun.com/document_detail/206069.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// order_attachment.txt
	AttachmentKey *string `json:"AttachmentKey,omitempty" xml:"AttachmentKey,omitempty"`
	// The business background of the data import, which helps reduce communication costs.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The ticket parameters.
	//
	// This parameter is required.
	ParamShrink *string `json:"Param,omitempty" xml:"Param,omitempty"`
	// The UID of the Alibaba Cloud account that actually calls the API operation.
	//
	// example:
	//
	// 21400447956867****
	RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
	// The list of relevant users.
	RelatedUserListShrink *string `json:"RelatedUserList,omitempty" xml:"RelatedUserList,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) or [ListUserTenants](https://help.aliyun.com/document_detail/198074.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s CreateDataImportOrderShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDataImportOrderShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDataImportOrderShrinkRequest) GetAttachmentKey() *string {
	return s.AttachmentKey
}

func (s *CreateDataImportOrderShrinkRequest) GetComment() *string {
	return s.Comment
}

func (s *CreateDataImportOrderShrinkRequest) GetParamShrink() *string {
	return s.ParamShrink
}

func (s *CreateDataImportOrderShrinkRequest) GetRealLoginUserUid() *string {
	return s.RealLoginUserUid
}

func (s *CreateDataImportOrderShrinkRequest) GetRelatedUserListShrink() *string {
	return s.RelatedUserListShrink
}

func (s *CreateDataImportOrderShrinkRequest) GetTid() *int64 {
	return s.Tid
}

func (s *CreateDataImportOrderShrinkRequest) SetAttachmentKey(v string) *CreateDataImportOrderShrinkRequest {
	s.AttachmentKey = &v
	return s
}

func (s *CreateDataImportOrderShrinkRequest) SetComment(v string) *CreateDataImportOrderShrinkRequest {
	s.Comment = &v
	return s
}

func (s *CreateDataImportOrderShrinkRequest) SetParamShrink(v string) *CreateDataImportOrderShrinkRequest {
	s.ParamShrink = &v
	return s
}

func (s *CreateDataImportOrderShrinkRequest) SetRealLoginUserUid(v string) *CreateDataImportOrderShrinkRequest {
	s.RealLoginUserUid = &v
	return s
}

func (s *CreateDataImportOrderShrinkRequest) SetRelatedUserListShrink(v string) *CreateDataImportOrderShrinkRequest {
	s.RelatedUserListShrink = &v
	return s
}

func (s *CreateDataImportOrderShrinkRequest) SetTid(v int64) *CreateDataImportOrderShrinkRequest {
	s.Tid = &v
	return s
}

func (s *CreateDataImportOrderShrinkRequest) Validate() error {
	return dara.Validate(s)
}
