// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceAddonReleasesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddonNameShrink(v string) *ListWorkspaceAddonReleasesShrinkRequest
	GetAddonNameShrink() *string
	SetEnvType(v string) *ListWorkspaceAddonReleasesShrinkRequest
	GetEnvType() *string
	SetMaxResults(v int32) *ListWorkspaceAddonReleasesShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListWorkspaceAddonReleasesShrinkRequest
	GetNextToken() *string
}

type ListWorkspaceAddonReleasesShrinkRequest struct {
	// The list of add-on names to query. You can specify 1 to 50 unique names.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["cloud-acs-ecs-monitor"]
	AddonNameShrink *string `json:"addonName,omitempty" xml:"addonName,omitempty"`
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

func (s ListWorkspaceAddonReleasesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) GetAddonNameShrink() *string {
	return s.AddonNameShrink
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) GetEnvType() *string {
	return s.EnvType
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) SetAddonNameShrink(v string) *ListWorkspaceAddonReleasesShrinkRequest {
	s.AddonNameShrink = &v
	return s
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) SetEnvType(v string) *ListWorkspaceAddonReleasesShrinkRequest {
	s.EnvType = &v
	return s
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) SetMaxResults(v int32) *ListWorkspaceAddonReleasesShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) SetNextToken(v string) *ListWorkspaceAddonReleasesShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceAddonReleasesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
