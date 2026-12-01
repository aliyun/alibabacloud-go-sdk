// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSnapshotsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSnapshotsRequest
	GetMaxResults() *int32
	SetName(v string) *ListSnapshotsRequest
	GetName() *string
	SetNextToken(v string) *ListSnapshotsRequest
	GetNextToken() *string
	SetResourceGroupID(v string) *ListSnapshotsRequest
	GetResourceGroupID() *string
	SetResourceTags(v []*ListSnapshotsRequestResourceTags) *ListSnapshotsRequest
	GetResourceTags() []*ListSnapshotsRequestResourceTags
	SetSandboxID(v string) *ListSnapshotsRequest
	GetSandboxID() *string
	SetTeamID(v string) *ListSnapshotsRequest
	GetTeamID() *string
}

type ListSnapshotsRequest struct {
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
	ResourceTags []*ListSnapshotsRequestResourceTags `json:"resourceTags" xml:"resourceTags" type:"Repeated"`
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

func (s ListSnapshotsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSnapshotsRequest) GoString() string {
	return s.String()
}

func (s *ListSnapshotsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSnapshotsRequest) GetName() *string {
	return s.Name
}

func (s *ListSnapshotsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSnapshotsRequest) GetResourceGroupID() *string {
	return s.ResourceGroupID
}

func (s *ListSnapshotsRequest) GetResourceTags() []*ListSnapshotsRequestResourceTags {
	return s.ResourceTags
}

func (s *ListSnapshotsRequest) GetSandboxID() *string {
	return s.SandboxID
}

func (s *ListSnapshotsRequest) GetTeamID() *string {
	return s.TeamID
}

func (s *ListSnapshotsRequest) SetMaxResults(v int32) *ListSnapshotsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSnapshotsRequest) SetName(v string) *ListSnapshotsRequest {
	s.Name = &v
	return s
}

func (s *ListSnapshotsRequest) SetNextToken(v string) *ListSnapshotsRequest {
	s.NextToken = &v
	return s
}

func (s *ListSnapshotsRequest) SetResourceGroupID(v string) *ListSnapshotsRequest {
	s.ResourceGroupID = &v
	return s
}

func (s *ListSnapshotsRequest) SetResourceTags(v []*ListSnapshotsRequestResourceTags) *ListSnapshotsRequest {
	s.ResourceTags = v
	return s
}

func (s *ListSnapshotsRequest) SetSandboxID(v string) *ListSnapshotsRequest {
	s.SandboxID = &v
	return s
}

func (s *ListSnapshotsRequest) SetTeamID(v string) *ListSnapshotsRequest {
	s.TeamID = &v
	return s
}

func (s *ListSnapshotsRequest) Validate() error {
	if s.ResourceTags != nil {
		for _, item := range s.ResourceTags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSnapshotsRequestResourceTags struct {
	// The tag key.
	//
	// example:
	//
	// env
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// prod
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ListSnapshotsRequestResourceTags) String() string {
	return dara.Prettify(s)
}

func (s ListSnapshotsRequestResourceTags) GoString() string {
	return s.String()
}

func (s *ListSnapshotsRequestResourceTags) GetKey() *string {
	return s.Key
}

func (s *ListSnapshotsRequestResourceTags) GetValue() *string {
	return s.Value
}

func (s *ListSnapshotsRequestResourceTags) SetKey(v string) *ListSnapshotsRequestResourceTags {
	s.Key = &v
	return s
}

func (s *ListSnapshotsRequestResourceTags) SetValue(v string) *ListSnapshotsRequestResourceTags {
	s.Value = &v
	return s
}

func (s *ListSnapshotsRequestResourceTags) Validate() error {
	return dara.Validate(s)
}
