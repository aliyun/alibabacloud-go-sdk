// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAnalyzersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzers(v []*ListAnalyzersResponseBodyAnalyzers) *ListAnalyzersResponseBody
	GetAnalyzers() []*ListAnalyzersResponseBodyAnalyzers
	SetNextToken(v string) *ListAnalyzersResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAnalyzersResponseBody
	GetRequestId() *string
}

type ListAnalyzersResponseBody struct {
	// The list of analyzer summary information.
	Analyzers []*ListAnalyzersResponseBodyAnalyzers `json:"Analyzers,omitempty" xml:"Analyzers,omitempty" type:"Repeated"`
	// The pagination token.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAnalyzersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzersResponseBody) GoString() string {
	return s.String()
}

func (s *ListAnalyzersResponseBody) GetAnalyzers() []*ListAnalyzersResponseBodyAnalyzers {
	return s.Analyzers
}

func (s *ListAnalyzersResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAnalyzersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAnalyzersResponseBody) SetAnalyzers(v []*ListAnalyzersResponseBodyAnalyzers) *ListAnalyzersResponseBody {
	s.Analyzers = v
	return s
}

func (s *ListAnalyzersResponseBody) SetNextToken(v string) *ListAnalyzersResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAnalyzersResponseBody) SetRequestId(v string) *ListAnalyzersResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAnalyzersResponseBody) Validate() error {
	if s.Analyzers != nil {
		for _, item := range s.Analyzers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAnalyzersResponseBodyAnalyzers struct {
	// The analyzer fault message.
	AnalyzerError *ListAnalyzersResponseBodyAnalyzersAnalyzerError `json:"AnalyzerError,omitempty" xml:"AnalyzerError,omitempty" type:"Struct"`
	// The ARN of the analyzer.
	//
	// example:
	//
	// acs:accessanalyzer:cn-hangzhou:1234567890:Analyzer/MyAnalyzer
	Arn *string `json:"Arn,omitempty" xml:"Arn,omitempty"`
	// The creation time. The time format is ISO 8601, and the time zone is UTC.
	//
	// example:
	//
	// 2024-02-01T08:00:00Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The last resource analyzed by the analyzer.
	LastAnalyzedResource *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource `json:"LastAnalyzedResource,omitempty" xml:"LastAnalyzedResource,omitempty" type:"Struct"`
	// The name of the analyzer.
	//
	// example:
	//
	// MyAnalyzer
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The scan scope of the analyzer.
	//
	// example:
	//
	// ResourceDirectory
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The current status of the analyzer.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The type of the analyzer.
	//
	// example:
	//
	// ExternalAccess
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListAnalyzersResponseBodyAnalyzers) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzersResponseBodyAnalyzers) GoString() string {
	return s.String()
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetAnalyzerError() *ListAnalyzersResponseBodyAnalyzersAnalyzerError {
	return s.AnalyzerError
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetArn() *string {
	return s.Arn
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetLastAnalyzedResource() *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource {
	return s.LastAnalyzedResource
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetName() *string {
	return s.Name
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetScope() *string {
	return s.Scope
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetStatus() *string {
	return s.Status
}

func (s *ListAnalyzersResponseBodyAnalyzers) GetType() *string {
	return s.Type
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetAnalyzerError(v *ListAnalyzersResponseBodyAnalyzersAnalyzerError) *ListAnalyzersResponseBodyAnalyzers {
	s.AnalyzerError = v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetArn(v string) *ListAnalyzersResponseBodyAnalyzers {
	s.Arn = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetCreatedTime(v string) *ListAnalyzersResponseBodyAnalyzers {
	s.CreatedTime = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetLastAnalyzedResource(v *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) *ListAnalyzersResponseBodyAnalyzers {
	s.LastAnalyzedResource = v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetName(v string) *ListAnalyzersResponseBodyAnalyzers {
	s.Name = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetScope(v string) *ListAnalyzersResponseBodyAnalyzers {
	s.Scope = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetStatus(v string) *ListAnalyzersResponseBodyAnalyzers {
	s.Status = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) SetType(v string) *ListAnalyzersResponseBodyAnalyzers {
	s.Type = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzers) Validate() error {
	if s.AnalyzerError != nil {
		if err := s.AnalyzerError.Validate(); err != nil {
			return err
		}
	}
	if s.LastAnalyzedResource != nil {
		if err := s.LastAnalyzedResource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAnalyzersResponseBodyAnalyzersAnalyzerError struct {
	// The error code.
	//
	// example:
	//
	// RESOURCE_DIRECTORY_DELETED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// The resource directory is not enabled.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
}

func (s ListAnalyzersResponseBodyAnalyzersAnalyzerError) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzersResponseBodyAnalyzersAnalyzerError) GoString() string {
	return s.String()
}

func (s *ListAnalyzersResponseBodyAnalyzersAnalyzerError) GetCode() *string {
	return s.Code
}

func (s *ListAnalyzersResponseBodyAnalyzersAnalyzerError) GetMessage() *string {
	return s.Message
}

func (s *ListAnalyzersResponseBodyAnalyzersAnalyzerError) SetCode(v string) *ListAnalyzersResponseBodyAnalyzersAnalyzerError {
	s.Code = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzersAnalyzerError) SetMessage(v string) *ListAnalyzersResponseBodyAnalyzersAnalyzerError {
	s.Message = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzersAnalyzerError) Validate() error {
	return dara.Validate(s)
}

type ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource struct {
	// The time when the last analysis was run. The time format is ISO 8601, and the time zone is UTC.
	//
	// example:
	//
	// 2024-03-01T10:00:00Z
	AnalyzedTime *string `json:"AnalyzedTime,omitempty" xml:"AnalyzedTime,omitempty"`
	// The ARN of the last resource analyzed by the analyzer.
	//
	// example:
	//
	// acs:oss:oss-cn-hangzhou:1234567890:my-bucket
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
}

func (s ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) GoString() string {
	return s.String()
}

func (s *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) GetAnalyzedTime() *string {
	return s.AnalyzedTime
}

func (s *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) SetAnalyzedTime(v string) *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource {
	s.AnalyzedTime = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) SetResourceArn(v string) *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource {
	s.ResourceArn = &v
	return s
}

func (s *ListAnalyzersResponseBodyAnalyzersLastAnalyzedResource) Validate() error {
	return dara.Validate(s)
}
