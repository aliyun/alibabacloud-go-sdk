// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceAddonReleasesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddonName(v []*string) *ListWorkspaceAddonReleasesRequest
	GetAddonName() []*string
	SetEnvType(v string) *ListWorkspaceAddonReleasesRequest
	GetEnvType() *string
	SetMaxResults(v int32) *ListWorkspaceAddonReleasesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListWorkspaceAddonReleasesRequest
	GetNextToken() *string
}

type ListWorkspaceAddonReleasesRequest struct {
	// The list of add-on names to query. You can specify 1 to 50 unique names.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["cloud-acs-ecs-monitor"]
	AddonName []*string `json:"addonName,omitempty" xml:"addonName,omitempty" type:"Repeated"`
	// The environment type. You can specify only one environment type per query. All returned releases belong to this environment type.
	//
	// This parameter is required.
	//
	// example:
	//
	// Cloud
	EnvType *string `json:"envType,omitempty" xml:"envType,omitempty"`
	// The maximum number of releases to return on each page. If this parameter is omitted or set to 0, the default value 100 is used. The maximum value is 1000.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Do not specify this parameter for the first request. For subsequent requests, use the nextToken value returned from the previous page. An empty response indicates that no more pages are available. The example only shows the format. Do not construct the token manually.
	//
	// example:
	//
	// MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDowLjE2NS4w
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListWorkspaceAddonReleasesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesRequest) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesRequest) GetAddonName() []*string {
	return s.AddonName
}

func (s *ListWorkspaceAddonReleasesRequest) GetEnvType() *string {
	return s.EnvType
}

func (s *ListWorkspaceAddonReleasesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspaceAddonReleasesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceAddonReleasesRequest) SetAddonName(v []*string) *ListWorkspaceAddonReleasesRequest {
	s.AddonName = v
	return s
}

func (s *ListWorkspaceAddonReleasesRequest) SetEnvType(v string) *ListWorkspaceAddonReleasesRequest {
	s.EnvType = &v
	return s
}

func (s *ListWorkspaceAddonReleasesRequest) SetMaxResults(v int32) *ListWorkspaceAddonReleasesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceAddonReleasesRequest) SetNextToken(v string) *ListWorkspaceAddonReleasesRequest {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceAddonReleasesRequest) Validate() error {
	return dara.Validate(s)
}
