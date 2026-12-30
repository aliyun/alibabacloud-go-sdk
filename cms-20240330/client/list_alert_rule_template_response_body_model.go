// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRuleTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*AlertRuleTemplate) *ListAlertRuleTemplateResponseBody
	GetData() []*AlertRuleTemplate
	SetMaxResults(v int32) *ListAlertRuleTemplateResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertRuleTemplateResponseBody
	GetNextToken() *string
	SetPageNumber(v int64) *ListAlertRuleTemplateResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *ListAlertRuleTemplateResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *ListAlertRuleTemplateResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListAlertRuleTemplateResponseBody
	GetTotal() *int64
}

type ListAlertRuleTemplateResponseBody struct {
	// The list of alert rule templates.
	Data []*AlertRuleTemplate `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The page size of the current response, which is the same as pageSize.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token for the next page in the paginated response. This parameter is empty if no next page exists. The current client does not use this token. Use pageNumber to turn pages.
	//
	// example:
	//
	// Mit2bmtzZGpodDQzby01dTQ5OHU2aGZkanMma2J2Z2ZqZXI=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 8bc1a7d0-8a4d-4769-b837-269085c329ae
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of templates that meet the query conditions.
	//
	// example:
	//
	// 40
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListAlertRuleTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplateResponseBody) GetData() []*AlertRuleTemplate {
	return s.Data
}

func (s *ListAlertRuleTemplateResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRuleTemplateResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRuleTemplateResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAlertRuleTemplateResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAlertRuleTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertRuleTemplateResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListAlertRuleTemplateResponseBody) SetData(v []*AlertRuleTemplate) *ListAlertRuleTemplateResponseBody {
	s.Data = v
	return s
}

func (s *ListAlertRuleTemplateResponseBody) SetMaxResults(v int32) *ListAlertRuleTemplateResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRuleTemplateResponseBody) SetNextToken(v string) *ListAlertRuleTemplateResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAlertRuleTemplateResponseBody) SetPageNumber(v int64) *ListAlertRuleTemplateResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListAlertRuleTemplateResponseBody) SetPageSize(v int64) *ListAlertRuleTemplateResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListAlertRuleTemplateResponseBody) SetRequestId(v string) *ListAlertRuleTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertRuleTemplateResponseBody) SetTotal(v int64) *ListAlertRuleTemplateResponseBody {
	s.Total = &v
	return s
}

func (s *ListAlertRuleTemplateResponseBody) Validate() error {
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
