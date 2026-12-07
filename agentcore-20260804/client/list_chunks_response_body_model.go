// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChunksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListChunksResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListChunksResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListChunksResponseBodyItems) *ListChunksResponseBody
	GetItems() []*ListChunksResponseBodyItems
	SetMaxResults(v int32) *ListChunksResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListChunksResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListChunksResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListChunksResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListChunksResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListChunksResponseBody
	GetTotalCount() *int64
}

type ListChunksResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The currently published chunks. Chunks within a single asset are sorted by chunkSeq. Chunks across assets are sorted by assetId and chunkSeq.
	Items []*ListChunksResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The page size used for this request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The description of the data masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The next token. Pass the nextToken from the previous response as is to continue pagination. If this parameter is empty, pagination ends.
	//
	// example:
	//
	// opaque-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of chunks that meet the filter conditions in the current published generation of the asset. This parameter is returned only when assetId is specified. It is not returned for cross-asset queries.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListChunksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListChunksResponseBody) GoString() string {
	return s.String()
}

func (s *ListChunksResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListChunksResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListChunksResponseBody) GetItems() []*ListChunksResponseBodyItems {
	return s.Items
}

func (s *ListChunksResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListChunksResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListChunksResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListChunksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListChunksResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListChunksResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListChunksResponseBody) SetCode(v string) *ListChunksResponseBody {
	s.Code = &v
	return s
}

func (s *ListChunksResponseBody) SetHttpStatusCode(v int32) *ListChunksResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListChunksResponseBody) SetItems(v []*ListChunksResponseBodyItems) *ListChunksResponseBody {
	s.Items = v
	return s
}

func (s *ListChunksResponseBody) SetMaxResults(v int32) *ListChunksResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListChunksResponseBody) SetMessage(v string) *ListChunksResponseBody {
	s.Message = &v
	return s
}

func (s *ListChunksResponseBody) SetNextToken(v string) *ListChunksResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListChunksResponseBody) SetRequestId(v string) *ListChunksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListChunksResponseBody) SetSuccess(v bool) *ListChunksResponseBody {
	s.Success = &v
	return s
}

func (s *ListChunksResponseBody) SetTotalCount(v int64) *ListChunksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListChunksResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListChunksResponseBodyItems struct {
	// The asset to which the chunk belongs.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The logical sequence number starting from 1 within the published asset. Re-chunking may change the sequence number. When editing, you must pass back the chunkToken of this item at the same time.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// The number of UTF-16 code units in the chunk content, following the EB ChunkSize metric.
	//
	// example:
	//
	// 512
	ChunkSize *int32 `json:"chunkSize,omitempty" xml:"chunkSize,omitempty"`
	// The opaque token passed back as is during updates. The token is verified against the current publish result at the beginning of the request. If the token has expired, an error is returned. After a pure enable or disable operation starts, the token does not follow new concurrent publish results. Do not parse or generate this token manually.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
	// The content of the currently published chunk.
	//
	// example:
	//
	// Welcome to the product
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Indicates whether the chunk is enabled. Disabled chunks do not participate in retrieval. Administrative permissions are still required for chunk O&M queries.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the original file corresponding to the published chunk.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The location in the original file, following the EB positioning format, such as p.3 for PDF, s.2 for PPT, or the worksheet name for spreadsheets. The old location is not returned if manual editing invalidates the mapping.
	//
	// example:
	//
	// p.3
	SourceLocation *string `json:"sourceLocation,omitempty" xml:"sourceLocation,omitempty"`
	// The hierarchical title path where the chunk is located. This parameter is not returned if the location cannot be determined.
	//
	// example:
	//
	// Product Guide > Configuration
	TitlePath *string `json:"titlePath,omitempty" xml:"titlePath,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListChunksResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListChunksResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListChunksResponseBodyItems) GetAssetId() *string {
	return s.AssetId
}

func (s *ListChunksResponseBodyItems) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *ListChunksResponseBodyItems) GetChunkSize() *int32 {
	return s.ChunkSize
}

func (s *ListChunksResponseBodyItems) GetChunkToken() *string {
	return s.ChunkToken
}

func (s *ListChunksResponseBodyItems) GetContent() *string {
	return s.Content
}

func (s *ListChunksResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListChunksResponseBodyItems) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListChunksResponseBodyItems) GetFileName() *string {
	return s.FileName
}

func (s *ListChunksResponseBodyItems) GetSourceLocation() *string {
	return s.SourceLocation
}

func (s *ListChunksResponseBodyItems) GetTitlePath() *string {
	return s.TitlePath
}

func (s *ListChunksResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListChunksResponseBodyItems) SetAssetId(v string) *ListChunksResponseBodyItems {
	s.AssetId = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetChunkSeq(v int32) *ListChunksResponseBodyItems {
	s.ChunkSeq = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetChunkSize(v int32) *ListChunksResponseBodyItems {
	s.ChunkSize = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetChunkToken(v string) *ListChunksResponseBodyItems {
	s.ChunkToken = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetContent(v string) *ListChunksResponseBodyItems {
	s.Content = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetCreatedAt(v string) *ListChunksResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetEnabled(v bool) *ListChunksResponseBodyItems {
	s.Enabled = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetFileName(v string) *ListChunksResponseBodyItems {
	s.FileName = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetSourceLocation(v string) *ListChunksResponseBodyItems {
	s.SourceLocation = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetTitlePath(v string) *ListChunksResponseBodyItems {
	s.TitlePath = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetUpdatedAt(v string) *ListChunksResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListChunksResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
