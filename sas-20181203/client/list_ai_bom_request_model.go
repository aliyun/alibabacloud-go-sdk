// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiBomRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBomName(v string) *ListAiBomRequest
	GetBomName() *string
	SetBomType(v int64) *ListAiBomRequest
	GetBomType() *int64
	SetCurrentPage(v int32) *ListAiBomRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListAiBomRequest
	GetLang() *string
	SetMaxResults(v int32) *ListAiBomRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAiBomRequest
	GetNextToken() *string
	SetPageSize(v int32) *ListAiBomRequest
	GetPageSize() *int32
	SetRiskStatus(v string) *ListAiBomRequest
	GetRiskStatus() *string
}

type ListAiBomRequest struct {
	// The BOM asset name, which is the asset subtype identifier. Fuzzy match is supported. The translated name is also reverse-looked up as an identifier for matching based on the Lang parameter. Sample values: ecsInstance, serverless, linJun, ecsImage, ecsSnapshot, containerImage, pai, modelArts, tiOne, sageMaker, azureAiService, and azureMachineLearning. For AI services and tools, this parameter specifies the specific service or tool name.
	//
	// example:
	//
	// ecsInstance
	BomName *string `json:"BomName,omitempty" xml:"BomName,omitempty"`
	// The BOM type. Valid values:
	//
	// - **0**: AI workload.
	//
	// - **1**: AI image artifact.
	//
	// - **2**: AI development and training.
	//
	// - **3**: AI service.
	//
	// - **4**: AI tool and component.
	//
	// If you do not specify this parameter, all types are queried.
	//
	// example:
	//
	// 0
	BomType *int64 `json:"BomType,omitempty" xml:"BomType,omitempty"`
	// The page number of the current page. Default value: 1. This parameter takes effect only when the value is greater than 0.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the language type for requests and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries per page for token-based pagination. This is a reserved parameter and does not take effect in the current version. Use CurrentPage and PageSize for pagination.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for token-based pagination. This is a reserved parameter and does not take effect in the current version. Use CurrentPage and PageSize for pagination.
	//
	// example:
	//
	// demo-next-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of entries to return on each page. Default value: 20. This parameter takes effect only when the value is greater than 0 and does not exceed 100. Otherwise, the default value 20 is used.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies whether to filter by risk status. Valid values:
	//
	// - **YES**: Returns only records with risks.
	//
	// - **NO**: Returns only records without risks.
	//
	// If you do not specify this parameter, no filtering is applied.
	//
	// example:
	//
	// YES
	RiskStatus *string `json:"RiskStatus,omitempty" xml:"RiskStatus,omitempty"`
}

func (s ListAiBomRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAiBomRequest) GoString() string {
	return s.String()
}

func (s *ListAiBomRequest) GetBomName() *string {
	return s.BomName
}

func (s *ListAiBomRequest) GetBomType() *int64 {
	return s.BomType
}

func (s *ListAiBomRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListAiBomRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAiBomRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAiBomRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAiBomRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAiBomRequest) GetRiskStatus() *string {
	return s.RiskStatus
}

func (s *ListAiBomRequest) SetBomName(v string) *ListAiBomRequest {
	s.BomName = &v
	return s
}

func (s *ListAiBomRequest) SetBomType(v int64) *ListAiBomRequest {
	s.BomType = &v
	return s
}

func (s *ListAiBomRequest) SetCurrentPage(v int32) *ListAiBomRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListAiBomRequest) SetLang(v string) *ListAiBomRequest {
	s.Lang = &v
	return s
}

func (s *ListAiBomRequest) SetMaxResults(v int32) *ListAiBomRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAiBomRequest) SetNextToken(v string) *ListAiBomRequest {
	s.NextToken = &v
	return s
}

func (s *ListAiBomRequest) SetPageSize(v int32) *ListAiBomRequest {
	s.PageSize = &v
	return s
}

func (s *ListAiBomRequest) SetRiskStatus(v string) *ListAiBomRequest {
	s.RiskStatus = &v
	return s
}

func (s *ListAiBomRequest) Validate() error {
	return dara.Validate(s)
}
