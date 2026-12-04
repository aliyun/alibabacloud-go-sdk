// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSandboxTemplatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeSandboxTemplatesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeSandboxTemplatesResponseBody
	GetNextToken() *string
	SetPageNumber(v int64) *DescribeSandboxTemplatesResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeSandboxTemplatesResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *DescribeSandboxTemplatesResponseBody
	GetRequestId() *string
	SetSandboxTemplates(v []*DescribeSandboxTemplatesResponseBodySandboxTemplates) *DescribeSandboxTemplatesResponseBody
	GetSandboxTemplates() []*DescribeSandboxTemplatesResponseBodySandboxTemplates
	SetTotalCount(v int64) *DescribeSandboxTemplatesResponseBody
	GetTotalCount() *int64
}

type DescribeSandboxTemplatesResponseBody struct {
	// The backup parameter. You can ignore this parameter.
	//
	// example:
	//
	// None
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The position from which the current read starts. An empty value indicates that the read starts from the beginning.
	//
	// example:
	//
	// AAAAAc3HCuYhJi/wvpk4xOr0VLYz/NvD85HpgBeRBCusEIeVQ0dHZH9jr+NP3X9Jx0iSoql55b9nd4PIDm252/a0f+U=
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// FE9C65D7-930F-57A5-A207-8C396329****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of sandbox templates.
	SandboxTemplates []*DescribeSandboxTemplatesResponseBodySandboxTemplates `json:"SandboxTemplates,omitempty" xml:"SandboxTemplates,omitempty" type:"Repeated"`
	// The total count of data under the current request conditions.
	//
	// example:
	//
	// 20
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeSandboxTemplatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSandboxTemplatesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSandboxTemplatesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSandboxTemplatesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSandboxTemplatesResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeSandboxTemplatesResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeSandboxTemplatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSandboxTemplatesResponseBody) GetSandboxTemplates() []*DescribeSandboxTemplatesResponseBodySandboxTemplates {
	return s.SandboxTemplates
}

func (s *DescribeSandboxTemplatesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeSandboxTemplatesResponseBody) SetMaxResults(v int32) *DescribeSandboxTemplatesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBody) SetNextToken(v string) *DescribeSandboxTemplatesResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBody) SetPageNumber(v int64) *DescribeSandboxTemplatesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBody) SetPageSize(v int64) *DescribeSandboxTemplatesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBody) SetRequestId(v string) *DescribeSandboxTemplatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBody) SetSandboxTemplates(v []*DescribeSandboxTemplatesResponseBodySandboxTemplates) *DescribeSandboxTemplatesResponseBody {
	s.SandboxTemplates = v
	return s
}

func (s *DescribeSandboxTemplatesResponseBody) SetTotalCount(v int64) *DescribeSandboxTemplatesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBody) Validate() error {
	if s.SandboxTemplates != nil {
		for _, item := range s.SandboxTemplates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSandboxTemplatesResponseBodySandboxTemplates struct {
	// The creation source of the sandbox template. Valid values:
	//
	// - user: Created by a user.
	//
	// - system: Created by the system.
	//
	// example:
	//
	// user
	CreatedBy *string `json:"CreatedBy,omitempty" xml:"CreatedBy,omitempty"`
	// The number of CPUs for the sandbox created by using this template.
	//
	// example:
	//
	// 2
	DefaultCpu *string `json:"DefaultCpu,omitempty" xml:"DefaultCpu,omitempty"`
	// The default disk space size of the sandbox created by using this template.
	//
	// example:
	//
	// 30Gi
	DefaultDisk *string `json:"DefaultDisk,omitempty" xml:"DefaultDisk,omitempty"`
	// The memory size of the sandbox created by using this template.
	//
	// example:
	//
	// 4Gi
	DefaultMemory *string `json:"DefaultMemory,omitempty" xml:"DefaultMemory,omitempty"`
	// The description of the sandbox template.
	//
	// example:
	//
	// code-interpreter-vpc
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether the sandbox created by using this template can access resources in the VPC where Supabase resides.
	//
	// example:
	//
	// true
	EnableVpcAccess *string `json:"EnableVpcAccess,omitempty" xml:"EnableVpcAccess,omitempty"`
	// The container image used by the sandbox template.
	//
	// example:
	//
	// registry.example.com/example/sandbox:1.0
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The name of the sandbox template.
	//
	// example:
	//
	// code-interpreter
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The number of replicas for the sandbox template.
	//
	// example:
	//
	// 1
	Replicas *int64 `json:"Replicas,omitempty" xml:"Replicas,omitempty"`
	// The custom tags of the sandbox template. The key is the tag name, and the value is the tag value.
	Tags map[string]*string `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The ID of the sandbox template. Specify this ID when you use the template to create a sandbox.
	//
	// example:
	//
	// code-interpreter-asdxxxx
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s DescribeSandboxTemplatesResponseBodySandboxTemplates) String() string {
	return dara.Prettify(s)
}

func (s DescribeSandboxTemplatesResponseBodySandboxTemplates) GoString() string {
	return s.String()
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetDefaultCpu() *string {
	return s.DefaultCpu
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetDefaultDisk() *string {
	return s.DefaultDisk
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetDefaultMemory() *string {
	return s.DefaultMemory
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetDescription() *string {
	return s.Description
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetEnableVpcAccess() *string {
	return s.EnableVpcAccess
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetImage() *string {
	return s.Image
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetName() *string {
	return s.Name
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetReplicas() *int64 {
	return s.Replicas
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetTags() map[string]*string {
	return s.Tags
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) GetTemplateId() *string {
	return s.TemplateId
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetCreatedBy(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.CreatedBy = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetDefaultCpu(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.DefaultCpu = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetDefaultDisk(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.DefaultDisk = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetDefaultMemory(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.DefaultMemory = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetDescription(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.Description = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetEnableVpcAccess(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.EnableVpcAccess = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetImage(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.Image = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetName(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.Name = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetReplicas(v int64) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.Replicas = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetTags(v map[string]*string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.Tags = v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) SetTemplateId(v string) *DescribeSandboxTemplatesResponseBodySandboxTemplates {
	s.TemplateId = &v
	return s
}

func (s *DescribeSandboxTemplatesResponseBodySandboxTemplates) Validate() error {
	return dara.Validate(s)
}
