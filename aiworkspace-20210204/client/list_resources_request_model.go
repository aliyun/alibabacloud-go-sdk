// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupName(v string) *ListResourcesRequest
	GetGroupName() *string
	SetLabels(v string) *ListResourcesRequest
	GetLabels() *string
	SetOption(v string) *ListResourcesRequest
	GetOption() *string
	SetPageNumber(v int64) *ListResourcesRequest
	GetPageNumber() *int64
	SetPageSize(v int32) *ListResourcesRequest
	GetPageSize() *int32
	SetProductTypes(v string) *ListResourcesRequest
	GetProductTypes() *string
	SetQuotaIds(v string) *ListResourcesRequest
	GetQuotaIds() *string
	SetResourceName(v string) *ListResourcesRequest
	GetResourceName() *string
	SetResourceTypes(v string) *ListResourcesRequest
	GetResourceTypes() *string
	SetVerbose(v bool) *ListResourcesRequest
	GetVerbose() *bool
	SetVerboseFields(v string) *ListResourcesRequest
	GetVerboseFields() *string
	SetWorkspaceId(v string) *ListResourcesRequest
	GetWorkspaceId() *string
}

type ListResourcesRequest struct {
	// The name of the resource group. For more information about how to obtain the name of a resource group, see [ListResources](https://help.aliyun.com/document_detail/449143.html).
	//
	// example:
	//
	// group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The collection of label filter conditions, separated by commas. Only resources that meet all these label conditions are returned.
	//
	// Currently, only resources whose ProductType is set to ACS support filtering by this parameter.
	//
	// example:
	//
	// system.supported.dsw=true,system.supported.dlc=true
	Labels *string `json:"Labels,omitempty" xml:"Labels,omitempty"`
	// The option. Valid values:
	//
	// - ListResourceByWorkspace (default): Retrieves the list of resources in a workspace.
	//
	// - ListResource: Retrieves the list of resources of a user.
	//
	// example:
	//
	// ListResourceByWorkspace
	Option *string `json:"Option,omitempty" xml:"Option,omitempty"`
	// The page number of the resources. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page in a paged query. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// **[Deprecated]*	- This field is deprecated and will be removed. Use the ResourceType field instead.
	//
	// example:
	//
	// MaxCompute
	ProductTypes *string `json:"ProductTypes,omitempty" xml:"ProductTypes,omitempty"`
	// The collection of quota IDs, separated by commas. Only resources that have all these quota IDs are returned.
	//
	//
	// > Currently, only resources whose ResourceTypes is set to ACS support filtering by this parameter.
	//
	// >
	//
	// example:
	//
	// quota-k******da,quota-cd******w
	QuotaIds *string `json:"QuotaIds,omitempty" xml:"QuotaIds,omitempty"`
	// The name of the resource. The name must meet the following requirements:
	//
	// - The name must be 3 to 28 characters in length.
	//
	// - The name must be unique within the same region.
	//
	// example:
	//
	// resource
	ResourceName *string `json:"ResourceName,omitempty" xml:"ResourceName,omitempty"`
	// The list of resource types. Valid values:
	//
	// - MaxCompute: MaxCompute resources
	//
	// - ECS: general computing resources
	//
	// - Lingjun: Lingjun AI computing resources
	//
	// - ACS: ACS compute resources
	//
	// - FLINK: Flink resources
	//
	// - SelfManagedAckPro: ACK Pro unified management cluster resources
	//
	// - SelfManagedAckLingjun: ACK Lingjun unified management cluster resources
	//
	// - SelfManagedASI: ASI unified management cluster resources (third-party cloud)
	//
	// example:
	//
	// MaxCompute
	ResourceTypes *string `json:"ResourceTypes,omitempty" xml:"ResourceTypes,omitempty"`
	// Specifies whether to display detailed information. Currently, the detailed information includes the Quotas field. Valid values:
	//
	// - true (default): Displays detailed information.
	//
	// - false: Does not display detailed information.
	//
	// example:
	//
	// true
	Verbose *bool `json:"Verbose,omitempty" xml:"Verbose,omitempty"`
	// The collection of fields to return, separated by commas. Valid values:
	//
	// - Quota
	//
	// - Label
	//
	// - IsDefault
	//
	// example:
	//
	// Quota,IsDefault
	VerboseFields *string `json:"VerboseFields,omitempty" xml:"VerboseFields,omitempty"`
	// The workspace ID. For more information about how to obtain a workspace ID, see [ListWorkspaces](https://help.aliyun.com/document_detail/449124.html).
	//
	// - If the Option parameter is set to ListResourceByWorkspace, this parameter is required.
	//
	// - If the Option parameter is set to ListResource, you do not need to specify this parameter.
	//
	// example:
	//
	// 123
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListResourcesRequest) GoString() string {
	return s.String()
}

func (s *ListResourcesRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *ListResourcesRequest) GetLabels() *string {
	return s.Labels
}

func (s *ListResourcesRequest) GetOption() *string {
	return s.Option
}

func (s *ListResourcesRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListResourcesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListResourcesRequest) GetProductTypes() *string {
	return s.ProductTypes
}

func (s *ListResourcesRequest) GetQuotaIds() *string {
	return s.QuotaIds
}

func (s *ListResourcesRequest) GetResourceName() *string {
	return s.ResourceName
}

func (s *ListResourcesRequest) GetResourceTypes() *string {
	return s.ResourceTypes
}

func (s *ListResourcesRequest) GetVerbose() *bool {
	return s.Verbose
}

func (s *ListResourcesRequest) GetVerboseFields() *string {
	return s.VerboseFields
}

func (s *ListResourcesRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListResourcesRequest) SetGroupName(v string) *ListResourcesRequest {
	s.GroupName = &v
	return s
}

func (s *ListResourcesRequest) SetLabels(v string) *ListResourcesRequest {
	s.Labels = &v
	return s
}

func (s *ListResourcesRequest) SetOption(v string) *ListResourcesRequest {
	s.Option = &v
	return s
}

func (s *ListResourcesRequest) SetPageNumber(v int64) *ListResourcesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListResourcesRequest) SetPageSize(v int32) *ListResourcesRequest {
	s.PageSize = &v
	return s
}

func (s *ListResourcesRequest) SetProductTypes(v string) *ListResourcesRequest {
	s.ProductTypes = &v
	return s
}

func (s *ListResourcesRequest) SetQuotaIds(v string) *ListResourcesRequest {
	s.QuotaIds = &v
	return s
}

func (s *ListResourcesRequest) SetResourceName(v string) *ListResourcesRequest {
	s.ResourceName = &v
	return s
}

func (s *ListResourcesRequest) SetResourceTypes(v string) *ListResourcesRequest {
	s.ResourceTypes = &v
	return s
}

func (s *ListResourcesRequest) SetVerbose(v bool) *ListResourcesRequest {
	s.Verbose = &v
	return s
}

func (s *ListResourcesRequest) SetVerboseFields(v string) *ListResourcesRequest {
	s.VerboseFields = &v
	return s
}

func (s *ListResourcesRequest) SetWorkspaceId(v string) *ListResourcesRequest {
	s.WorkspaceId = &v
	return s
}

func (s *ListResourcesRequest) Validate() error {
	return dara.Validate(s)
}
