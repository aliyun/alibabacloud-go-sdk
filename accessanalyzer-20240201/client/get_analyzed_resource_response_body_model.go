// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAnalyzedResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetAnalyzedResourceResponseBody
	GetRequestId() *string
	SetResource(v *GetAnalyzedResourceResponseBodyResource) *GetAnalyzedResourceResponseBody
	GetResource() *GetAnalyzedResourceResponseBodyResource
}

type GetAnalyzedResourceResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// E50DF194-4173-5ECF-A2C1-EB2BF7C54868
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The details of the analyzed resource.
	Resource *GetAnalyzedResourceResponseBodyResource `json:"Resource,omitempty" xml:"Resource,omitempty" type:"Struct"`
}

func (s GetAnalyzedResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzedResourceResponseBody) GoString() string {
	return s.String()
}

func (s *GetAnalyzedResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAnalyzedResourceResponseBody) GetResource() *GetAnalyzedResourceResponseBodyResource {
	return s.Resource
}

func (s *GetAnalyzedResourceResponseBody) SetRequestId(v string) *GetAnalyzedResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAnalyzedResourceResponseBody) SetResource(v *GetAnalyzedResourceResponseBodyResource) *GetAnalyzedResourceResponseBody {
	s.Resource = v
	return s
}

func (s *GetAnalyzedResourceResponseBody) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAnalyzedResourceResponseBodyResource struct {
	// The list of actions that external principals are allowed to perform on the resource. This parameter is returned only when an external access finding exists for the resource.
	Actions []*string `json:"Actions,omitempty" xml:"Actions,omitempty" type:"Repeated"`
	// The time when the resource was last analyzed. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2026-05-19T08:02:36Z
	AnalyzedTime *string `json:"AnalyzedTime,omitempty" xml:"AnalyzedTime,omitempty"`
	// The time when the finding for the resource was created. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2026-05-18T14:04:55Z
	CreatedTime *string `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The reason for the analysis error, if an error occurred during analysis.
	//
	// example:
	//
	// ACCESS_DENIED
	Error *string `json:"Error,omitempty" xml:"Error,omitempty"`
	// Indicates whether all external access is allowed.
	//
	// example:
	//
	// true
	IsPublic *bool `json:"IsPublic,omitempty" xml:"IsPublic,omitempty"`
	// The resource ARN.
	//
	// example:
	//
	// acs:ram::1944809621972557:role/testrole
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
	// The ID of the account that owns the resource.
	//
	// example:
	//
	// 1944809621972557
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The resource type.
	//
	// example:
	//
	// ACS::RAM::Role
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The exposure paths. This parameter has a value only when the resource type is OSS Bucket.
	SourceTypes []*string `json:"SourceTypes,omitempty" xml:"SourceTypes,omitempty" type:"Repeated"`
	// The current status of the finding generated from the analyzed resource.
	//
	// example:
	//
	// Active
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the finding for the resource was updated. The time is in ISO 8601 format in UTC.
	//
	// example:
	//
	// 2026-05-19T08:02:36Z
	UpdatedTime *string `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
}

func (s GetAnalyzedResourceResponseBodyResource) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzedResourceResponseBodyResource) GoString() string {
	return s.String()
}

func (s *GetAnalyzedResourceResponseBodyResource) GetActions() []*string {
	return s.Actions
}

func (s *GetAnalyzedResourceResponseBodyResource) GetAnalyzedTime() *string {
	return s.AnalyzedTime
}

func (s *GetAnalyzedResourceResponseBodyResource) GetCreatedTime() *string {
	return s.CreatedTime
}

func (s *GetAnalyzedResourceResponseBodyResource) GetError() *string {
	return s.Error
}

func (s *GetAnalyzedResourceResponseBodyResource) GetIsPublic() *bool {
	return s.IsPublic
}

func (s *GetAnalyzedResourceResponseBodyResource) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *GetAnalyzedResourceResponseBodyResource) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *GetAnalyzedResourceResponseBodyResource) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetAnalyzedResourceResponseBodyResource) GetSourceTypes() []*string {
	return s.SourceTypes
}

func (s *GetAnalyzedResourceResponseBodyResource) GetStatus() *string {
	return s.Status
}

func (s *GetAnalyzedResourceResponseBodyResource) GetUpdatedTime() *string {
	return s.UpdatedTime
}

func (s *GetAnalyzedResourceResponseBodyResource) SetActions(v []*string) *GetAnalyzedResourceResponseBodyResource {
	s.Actions = v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetAnalyzedTime(v string) *GetAnalyzedResourceResponseBodyResource {
	s.AnalyzedTime = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetCreatedTime(v string) *GetAnalyzedResourceResponseBodyResource {
	s.CreatedTime = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetError(v string) *GetAnalyzedResourceResponseBodyResource {
	s.Error = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetIsPublic(v bool) *GetAnalyzedResourceResponseBodyResource {
	s.IsPublic = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetResourceArn(v string) *GetAnalyzedResourceResponseBodyResource {
	s.ResourceArn = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetResourceOwnerAccount(v string) *GetAnalyzedResourceResponseBodyResource {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetResourceType(v string) *GetAnalyzedResourceResponseBodyResource {
	s.ResourceType = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetSourceTypes(v []*string) *GetAnalyzedResourceResponseBodyResource {
	s.SourceTypes = v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetStatus(v string) *GetAnalyzedResourceResponseBodyResource {
	s.Status = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) SetUpdatedTime(v string) *GetAnalyzedResourceResponseBodyResource {
	s.UpdatedTime = &v
	return s
}

func (s *GetAnalyzedResourceResponseBodyResource) Validate() error {
	return dara.Validate(s)
}
