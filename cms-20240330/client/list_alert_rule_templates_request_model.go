// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertRuleTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleTemplateId(v string) *ListAlertRuleTemplatesRequest
	GetAlertRuleTemplateId() *string
	SetBizSource(v string) *ListAlertRuleTemplatesRequest
	GetBizSource() *string
	SetIncludeDetails(v bool) *ListAlertRuleTemplatesRequest
	GetIncludeDetails() *bool
	SetMaxResults(v int32) *ListAlertRuleTemplatesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertRuleTemplatesRequest
	GetNextToken() *string
}

type ListAlertRuleTemplatesRequest struct {
	// The UUID of the alert rule template.
	//
	// example:
	//
	// a1b2c3d4-e5f6-7890-1234-567890abcdef
	AlertRuleTemplateId *string `json:"alertRuleTemplateId,omitempty" xml:"alertRuleTemplateId,omitempty"`
	// The business source (monitoring type). Valid values:
	//
	// - CI: CloudInsight.
	//
	// - CMS_ENT: Hybrid Cloud Monitoring.
	//
	// example:
	//
	// CMS_ENT
	BizSource *string `json:"bizSource,omitempty" xml:"bizSource,omitempty"`
	// Specifies whether to include the detailed information of the templates. If this parameter is set to false, only the alertTemplateId, displayNameCn, displayNameEn, descriptionCn, and descriptionEn fields are returned.
	//
	// example:
	//
	// true
	IncludeDetails *bool `json:"includeDetails,omitempty" xml:"includeDetails,omitempty"`
	// The maximum number of results to return per request.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The page number to query. The value starts from 1 and is passed as a string. When you query the next page based on the previous response, pass the page number before the first hyphen in the nextToken value of the response.
	//
	// example:
	//
	// 2
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListAlertRuleTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertRuleTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListAlertRuleTemplatesRequest) GetAlertRuleTemplateId() *string {
	return s.AlertRuleTemplateId
}

func (s *ListAlertRuleTemplatesRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *ListAlertRuleTemplatesRequest) GetIncludeDetails() *bool {
	return s.IncludeDetails
}

func (s *ListAlertRuleTemplatesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertRuleTemplatesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertRuleTemplatesRequest) SetAlertRuleTemplateId(v string) *ListAlertRuleTemplatesRequest {
	s.AlertRuleTemplateId = &v
	return s
}

func (s *ListAlertRuleTemplatesRequest) SetBizSource(v string) *ListAlertRuleTemplatesRequest {
	s.BizSource = &v
	return s
}

func (s *ListAlertRuleTemplatesRequest) SetIncludeDetails(v bool) *ListAlertRuleTemplatesRequest {
	s.IncludeDetails = &v
	return s
}

func (s *ListAlertRuleTemplatesRequest) SetMaxResults(v int32) *ListAlertRuleTemplatesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertRuleTemplatesRequest) SetNextToken(v string) *ListAlertRuleTemplatesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertRuleTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
