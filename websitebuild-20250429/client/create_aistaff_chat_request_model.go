// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAIStaffChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *CreateAIStaffChatRequest
	GetBizId() *string
	SetChatId(v string) *CreateAIStaffChatRequest
	GetChatId() *string
	SetClientToken(v string) *CreateAIStaffChatRequest
	GetClientToken() *string
	SetConversationId(v string) *CreateAIStaffChatRequest
	GetConversationId() *string
	SetMessages(v []*CreateAIStaffChatRequestMessages) *CreateAIStaffChatRequest
	GetMessages() []*CreateAIStaffChatRequestMessages
	SetMetaData(v map[string]*string) *CreateAIStaffChatRequest
	GetMetaData() map[string]*string
}

type CreateAIStaffChatRequest struct {
	// The site ID.
	//
	// example:
	//
	// WS20250801154628000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The chat ID. Pass this parameter when resuming from an interruption.
	//
	// example:
	//
	// 3b465fe1-6f06-4899-af9f-d43d9338df25
	ChatId *string `json:"ChatId,omitempty" xml:"ChatId,omitempty"`
	// The optional business idempotency token. The same token under the same primary account must correspond to the same input.
	//
	// example:
	//
	// 27d4520e-90ab-49a2-a164-7d48e8a82115
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The conversation ID.
	//
	// example:
	//
	// 5b7105a2-2999-430b-ba23-ba09149d5434
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// The list of conversation messages.
	Messages []*CreateAIStaffChatRequestMessages `json:"Messages,omitempty" xml:"Messages,omitempty" type:"Repeated"`
	// The additional conversation information.
	//
	// example:
	//
	// {}
	MetaData map[string]*string `json:"MetaData,omitempty" xml:"MetaData,omitempty"`
}

func (s CreateAIStaffChatRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAIStaffChatRequest) GoString() string {
	return s.String()
}

func (s *CreateAIStaffChatRequest) GetBizId() *string {
	return s.BizId
}

func (s *CreateAIStaffChatRequest) GetChatId() *string {
	return s.ChatId
}

func (s *CreateAIStaffChatRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAIStaffChatRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *CreateAIStaffChatRequest) GetMessages() []*CreateAIStaffChatRequestMessages {
	return s.Messages
}

func (s *CreateAIStaffChatRequest) GetMetaData() map[string]*string {
	return s.MetaData
}

func (s *CreateAIStaffChatRequest) SetBizId(v string) *CreateAIStaffChatRequest {
	s.BizId = &v
	return s
}

func (s *CreateAIStaffChatRequest) SetChatId(v string) *CreateAIStaffChatRequest {
	s.ChatId = &v
	return s
}

func (s *CreateAIStaffChatRequest) SetClientToken(v string) *CreateAIStaffChatRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAIStaffChatRequest) SetConversationId(v string) *CreateAIStaffChatRequest {
	s.ConversationId = &v
	return s
}

func (s *CreateAIStaffChatRequest) SetMessages(v []*CreateAIStaffChatRequestMessages) *CreateAIStaffChatRequest {
	s.Messages = v
	return s
}

func (s *CreateAIStaffChatRequest) SetMetaData(v map[string]*string) *CreateAIStaffChatRequest {
	s.MetaData = v
	return s
}

func (s *CreateAIStaffChatRequest) Validate() error {
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAIStaffChatRequestMessages struct {
	// The message content.
	//
	// example:
	//
	// {\"CodeRevision\": \"1750040991876284109\"}
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The content type.
	//
	// example:
	//
	// application/octet-stream
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The business extension metadata in map format. Must be a JSON string.
	//
	// example:
	//
	// {}
	MetaData map[string]*string `json:"MetaData,omitempty" xml:"MetaData,omitempty"`
	// The conversation role.
	//
	// example:
	//
	// polarx_dn
	Role *string `json:"Role,omitempty" xml:"Role,omitempty"`
	// The file type.
	//
	// example:
	//
	// risk
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateAIStaffChatRequestMessages) String() string {
	return dara.Prettify(s)
}

func (s CreateAIStaffChatRequestMessages) GoString() string {
	return s.String()
}

func (s *CreateAIStaffChatRequestMessages) GetContent() *string {
	return s.Content
}

func (s *CreateAIStaffChatRequestMessages) GetContentType() *string {
	return s.ContentType
}

func (s *CreateAIStaffChatRequestMessages) GetMetaData() map[string]*string {
	return s.MetaData
}

func (s *CreateAIStaffChatRequestMessages) GetRole() *string {
	return s.Role
}

func (s *CreateAIStaffChatRequestMessages) GetType() *string {
	return s.Type
}

func (s *CreateAIStaffChatRequestMessages) SetContent(v string) *CreateAIStaffChatRequestMessages {
	s.Content = &v
	return s
}

func (s *CreateAIStaffChatRequestMessages) SetContentType(v string) *CreateAIStaffChatRequestMessages {
	s.ContentType = &v
	return s
}

func (s *CreateAIStaffChatRequestMessages) SetMetaData(v map[string]*string) *CreateAIStaffChatRequestMessages {
	s.MetaData = v
	return s
}

func (s *CreateAIStaffChatRequestMessages) SetRole(v string) *CreateAIStaffChatRequestMessages {
	s.Role = &v
	return s
}

func (s *CreateAIStaffChatRequestMessages) SetType(v string) *CreateAIStaffChatRequestMessages {
	s.Type = &v
	return s
}

func (s *CreateAIStaffChatRequestMessages) Validate() error {
	return dara.Validate(s)
}
