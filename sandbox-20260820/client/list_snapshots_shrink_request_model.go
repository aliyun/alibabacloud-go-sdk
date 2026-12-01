// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSnapshotsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSnapshotsShrinkRequest
	GetMaxResults() *int32
	SetName(v string) *ListSnapshotsShrinkRequest
	GetName() *string
	SetNextToken(v string) *ListSnapshotsShrinkRequest
	GetNextToken() *string
	SetResourceGroupID(v string) *ListSnapshotsShrinkRequest
	GetResourceGroupID() *string
	SetResourceTagsShrink(v string) *ListSnapshotsShrinkRequest
	GetResourceTagsShrink() *string
	SetSandboxID(v string) *ListSnapshotsShrinkRequest
	GetSandboxID() *string
	SetTeamID(v string) *ListSnapshotsShrinkRequest
	GetTeamID() *string
}

type ListSnapshotsShrinkRequest struct {
	// The maximum number of entries to return per page. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The snapshot name filter. The matching rules are the same as the name parameter of the E2B list API, which is applied as a post-query filter.
	//
	// example:
	//
	// deps-ready
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The pagination cursor. Omit this parameter for the first query. For subsequent queries, use the nextToken returned from the previous page.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0oL2eJ2pK6
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The resource group ID. This parameter is active only when teamID is also specified. It performs an exact match on the resource group projection written during creation.
	//
	// example:
	//
	// rg-acfmzabcdefg
	ResourceGroupID *string `json:"resourceGroupID,omitempty" xml:"resourceGroupID,omitempty"`
	// The resource tag filter conditions. Pass a single JSON array string to match user tag keys and values.
	ResourceTagsShrink *string `json:"resourceTags,omitempty" xml:"resourceTags,omitempty"`
	// The source sandbox ID. Performs an exact match on the source sandbox from which the snapshot was created.
	//
	// example:
	//
	// sbx-0123456789abcdef
	SandboxID *string `json:"sandboxID,omitempty" xml:"sandboxID,omitempty"`
	// The team ID. If specified, only snapshots under this team are returned. If omitted, snapshots are listed within the account scope.
	//
	// example:
	//
	// team-0123456789abcdef
	TeamID *string `json:"teamID,omitempty" xml:"teamID,omitempty"`
}

func (s ListSnapshotsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSnapshotsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListSnapshotsShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSnapshotsShrinkRequest) GetName() *string {
	return s.Name
}

func (s *ListSnapshotsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSnapshotsShrinkRequest) GetResourceGroupID() *string {
	return s.ResourceGroupID
}

func (s *ListSnapshotsShrinkRequest) GetResourceTagsShrink() *string {
	return s.ResourceTagsShrink
}

func (s *ListSnapshotsShrinkRequest) GetSandboxID() *string {
	return s.SandboxID
}

func (s *ListSnapshotsShrinkRequest) GetTeamID() *string {
	return s.TeamID
}

func (s *ListSnapshotsShrinkRequest) SetMaxResults(v int32) *ListSnapshotsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSnapshotsShrinkRequest) SetName(v string) *ListSnapshotsShrinkRequest {
	s.Name = &v
	return s
}

func (s *ListSnapshotsShrinkRequest) SetNextToken(v string) *ListSnapshotsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListSnapshotsShrinkRequest) SetResourceGroupID(v string) *ListSnapshotsShrinkRequest {
	s.ResourceGroupID = &v
	return s
}

func (s *ListSnapshotsShrinkRequest) SetResourceTagsShrink(v string) *ListSnapshotsShrinkRequest {
	s.ResourceTagsShrink = &v
	return s
}

func (s *ListSnapshotsShrinkRequest) SetSandboxID(v string) *ListSnapshotsShrinkRequest {
	s.SandboxID = &v
	return s
}

func (s *ListSnapshotsShrinkRequest) SetTeamID(v string) *ListSnapshotsShrinkRequest {
	s.TeamID = &v
	return s
}

func (s *ListSnapshotsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
