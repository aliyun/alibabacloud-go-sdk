// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTagsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *UpdateTagsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *UpdateTagsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *UpdateTagsResponseBody
	GetRequestId() *string
	SetTag(v *UpdateTagsResponseBodyTag) *UpdateTagsResponseBody
	GetTag() *UpdateTagsResponseBodyTag
}

type UpdateTagsResponseBody struct {
	// The reserved field for the number of entries per page. Pagination is not required for updating tags, so this field may be empty.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The reserved token for the next page. Pagination is not required for updating tags, so this field may be empty.
	//
	// example:
	//
	// AAAAASLVeIxed4466E0LVmGkzwS6hJKd9DGVGMDRM6Lu****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4A15D31E-B38B-5F7F-8DC0-1C74408875AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The response object for the tag update. The current API operation does not return the updated tag list. Use ListTags to query the tags.
	Tag *UpdateTagsResponseBodyTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Struct"`
}

func (s UpdateTagsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTagsResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTagsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *UpdateTagsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *UpdateTagsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTagsResponseBody) GetTag() *UpdateTagsResponseBodyTag {
	return s.Tag
}

func (s *UpdateTagsResponseBody) SetMaxResults(v int32) *UpdateTagsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *UpdateTagsResponseBody) SetNextToken(v string) *UpdateTagsResponseBody {
	s.NextToken = &v
	return s
}

func (s *UpdateTagsResponseBody) SetRequestId(v string) *UpdateTagsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTagsResponseBody) SetTag(v *UpdateTagsResponseBodyTag) *UpdateTagsResponseBody {
	s.Tag = v
	return s
}

func (s *UpdateTagsResponseBody) Validate() error {
	if s.Tag != nil {
		if err := s.Tag.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateTagsResponseBodyTag struct {
	// The reserved field for the tag name. This field may be empty if the current update is successful.
	//
	// example:
	//
	// Reviewed
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
}

func (s UpdateTagsResponseBodyTag) String() string {
	return dara.Prettify(s)
}

func (s UpdateTagsResponseBodyTag) GoString() string {
	return s.String()
}

func (s *UpdateTagsResponseBodyTag) GetTag() *string {
	return s.Tag
}

func (s *UpdateTagsResponseBodyTag) SetTag(v string) *UpdateTagsResponseBodyTag {
	s.Tag = &v
	return s
}

func (s *UpdateTagsResponseBodyTag) Validate() error {
	return dara.Validate(s)
}
