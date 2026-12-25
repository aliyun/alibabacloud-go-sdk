// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOrderShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttachmentKey(v string) *CreateOrderShrinkRequest
	GetAttachmentKey() *string
	SetComment(v string) *CreateOrderShrinkRequest
	GetComment() *string
	SetParentId(v int64) *CreateOrderShrinkRequest
	GetParentId() *int64
	SetPluginParamShrink(v string) *CreateOrderShrinkRequest
	GetPluginParamShrink() *string
	SetPluginType(v string) *CreateOrderShrinkRequest
	GetPluginType() *string
	SetRealLoginUserUid(v string) *CreateOrderShrinkRequest
	GetRealLoginUserUid() *string
	SetRelatedUserList(v string) *CreateOrderShrinkRequest
	GetRelatedUserList() *string
	SetTid(v int64) *CreateOrderShrinkRequest
	GetTid() *int64
}

type CreateOrderShrinkRequest struct {
	// The key of the attachment returned after the attachment is uploaded. You can call the [GetUserUploadFileJob](https://help.aliyun.com/document_detail/206069.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// test_AttachmentKey
	AttachmentKey *string `json:"AttachmentKey,omitempty" xml:"AttachmentKey,omitempty"`
	// The description of the ticket.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The ID of the associated parent ticket.
	//
	// example:
	//
	// 12***
	ParentId *int64 `json:"ParentId,omitempty" xml:"ParentId,omitempty"`
	// The parameters for creating the ticket, in JSON format. The parameter settings vary by ticket type. For more information, see **Supplementary description of PluginParam*	- below the table.
	//
	// This parameter is required.
	//
	// example:
	//
	// {PluginParam_test}
	PluginParamShrink *string `json:"PluginParam,omitempty" xml:"PluginParam,omitempty"`
	// The ticket type. For valid values, see [PluginType parameter description](https://help.aliyun.com/document_detail/429109.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// DATA_EXPORT
	PluginType *string `json:"PluginType,omitempty" xml:"PluginType,omitempty"`
	// The UID of the Alibaba Cloud account of the user who actually calls the API operation.
	//
	// example:
	//
	// 21400447956867****
	RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
	// The list of user IDs of the stakeholders for the ticket. Separate multiple user IDs with commas (,).
	//
	// example:
	//
	// user1,user2
	RelatedUserList *string `json:"RelatedUserList,omitempty" xml:"RelatedUserList,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) or [ListUserTenants](https://help.aliyun.com/document_detail/198074.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s CreateOrderShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOrderShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateOrderShrinkRequest) GetAttachmentKey() *string {
	return s.AttachmentKey
}

func (s *CreateOrderShrinkRequest) GetComment() *string {
	return s.Comment
}

func (s *CreateOrderShrinkRequest) GetParentId() *int64 {
	return s.ParentId
}

func (s *CreateOrderShrinkRequest) GetPluginParamShrink() *string {
	return s.PluginParamShrink
}

func (s *CreateOrderShrinkRequest) GetPluginType() *string {
	return s.PluginType
}

func (s *CreateOrderShrinkRequest) GetRealLoginUserUid() *string {
	return s.RealLoginUserUid
}

func (s *CreateOrderShrinkRequest) GetRelatedUserList() *string {
	return s.RelatedUserList
}

func (s *CreateOrderShrinkRequest) GetTid() *int64 {
	return s.Tid
}

func (s *CreateOrderShrinkRequest) SetAttachmentKey(v string) *CreateOrderShrinkRequest {
	s.AttachmentKey = &v
	return s
}

func (s *CreateOrderShrinkRequest) SetComment(v string) *CreateOrderShrinkRequest {
	s.Comment = &v
	return s
}

func (s *CreateOrderShrinkRequest) SetParentId(v int64) *CreateOrderShrinkRequest {
	s.ParentId = &v
	return s
}

func (s *CreateOrderShrinkRequest) SetPluginParamShrink(v string) *CreateOrderShrinkRequest {
	s.PluginParamShrink = &v
	return s
}

func (s *CreateOrderShrinkRequest) SetPluginType(v string) *CreateOrderShrinkRequest {
	s.PluginType = &v
	return s
}

func (s *CreateOrderShrinkRequest) SetRealLoginUserUid(v string) *CreateOrderShrinkRequest {
	s.RealLoginUserUid = &v
	return s
}

func (s *CreateOrderShrinkRequest) SetRelatedUserList(v string) *CreateOrderShrinkRequest {
	s.RelatedUserList = &v
	return s
}

func (s *CreateOrderShrinkRequest) SetTid(v int64) *CreateOrderShrinkRequest {
	s.Tid = &v
	return s
}

func (s *CreateOrderShrinkRequest) Validate() error {
	return dara.Validate(s)
}
