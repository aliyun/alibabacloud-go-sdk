// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChunksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetId(v string) *ListChunksRequest
	GetAssetId() *string
	SetChunkType(v string) *ListChunksRequest
	GetChunkType() *string
	SetEnabled(v bool) *ListChunksRequest
	GetEnabled() *bool
	SetKeyword(v string) *ListChunksRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListChunksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListChunksRequest
	GetNextToken() *string
}

type ListChunksRequest struct {
	// Optional. If specified, only chunks of the current published generation for this asset are queried. If omitted, the entire knowledge base is queried.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// If omitted, all chunk types supported by the knowledge base are returned. For plain text knowledge bases, only TEXT is returned. Valid values: TEXT, IMAGE, AUDIO, and VIDEO. Keep this parameter unchanged during pagination.
	//
	// example:
	//
	// IMAGE
	ChunkType *string `json:"chunkType,omitempty" xml:"chunkType,omitempty"`
	// Specifies whether to filter by enabled status. If set to true, only enabled chunks are queried. If set to false, only disabled chunks are queried. If omitted, chunks are not filtered by enabled status.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Filters chunks by content keywords. The maximum length is 1,024 characters. This parameter is allowed only when assetId is specified. Otherwise, an InvalidParameter error is returned.
	//
	// example:
	//
	// Product documentation
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// Valid values: 0 to 100. If this parameter is omitted or set to 0, the default value 20 is used.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The nextToken returned in the previous response. It is bound to the tenant, workspace, knowledge base, filter conditions, and sorting order, and cannot be reused across different scopes. If assetId is specified, it is also bound to the current publish result. If the publish result changes, a VersionConflict (409) error is returned. Cross-asset pagination is sorted by assetId and chunkSeq, and a full-knowledge-base snapshot is not guaranteed.
	//
	// example:
	//
	// opaque-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListChunksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListChunksRequest) GoString() string {
	return s.String()
}

func (s *ListChunksRequest) GetAssetId() *string {
	return s.AssetId
}

func (s *ListChunksRequest) GetChunkType() *string {
	return s.ChunkType
}

func (s *ListChunksRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListChunksRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListChunksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListChunksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListChunksRequest) SetAssetId(v string) *ListChunksRequest {
	s.AssetId = &v
	return s
}

func (s *ListChunksRequest) SetChunkType(v string) *ListChunksRequest {
	s.ChunkType = &v
	return s
}

func (s *ListChunksRequest) SetEnabled(v bool) *ListChunksRequest {
	s.Enabled = &v
	return s
}

func (s *ListChunksRequest) SetKeyword(v string) *ListChunksRequest {
	s.Keyword = &v
	return s
}

func (s *ListChunksRequest) SetMaxResults(v int32) *ListChunksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListChunksRequest) SetNextToken(v string) *ListChunksRequest {
	s.NextToken = &v
	return s
}

func (s *ListChunksRequest) Validate() error {
	return dara.Validate(s)
}
