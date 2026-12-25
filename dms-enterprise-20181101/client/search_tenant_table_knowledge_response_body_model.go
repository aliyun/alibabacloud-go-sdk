// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchTenantTableKnowledgeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*TableKnowledgeVO) *SearchTenantTableKnowledgeResponseBody
	GetData() []*TableKnowledgeVO
	SetErrorCode(v string) *SearchTenantTableKnowledgeResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *SearchTenantTableKnowledgeResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *SearchTenantTableKnowledgeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SearchTenantTableKnowledgeResponseBody
	GetSuccess() *bool
}

type SearchTenantTableKnowledgeResponseBody struct {
	// The list of table knowledge.
	Data []*TableKnowledgeVO `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SearchTenantTableKnowledgeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SearchTenantTableKnowledgeResponseBody) GoString() string {
	return s.String()
}

func (s *SearchTenantTableKnowledgeResponseBody) GetData() []*TableKnowledgeVO {
	return s.Data
}

func (s *SearchTenantTableKnowledgeResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *SearchTenantTableKnowledgeResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *SearchTenantTableKnowledgeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SearchTenantTableKnowledgeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SearchTenantTableKnowledgeResponseBody) SetData(v []*TableKnowledgeVO) *SearchTenantTableKnowledgeResponseBody {
	s.Data = v
	return s
}

func (s *SearchTenantTableKnowledgeResponseBody) SetErrorCode(v string) *SearchTenantTableKnowledgeResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *SearchTenantTableKnowledgeResponseBody) SetErrorMessage(v string) *SearchTenantTableKnowledgeResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *SearchTenantTableKnowledgeResponseBody) SetRequestId(v string) *SearchTenantTableKnowledgeResponseBody {
	s.RequestId = &v
	return s
}

func (s *SearchTenantTableKnowledgeResponseBody) SetSuccess(v bool) *SearchTenantTableKnowledgeResponseBody {
	s.Success = &v
	return s
}

func (s *SearchTenantTableKnowledgeResponseBody) Validate() error {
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
