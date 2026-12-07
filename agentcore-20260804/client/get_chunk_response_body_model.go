// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetChunkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetChunkResponseBody
	GetCode() *string
	SetData(v *GetChunkResponseBodyData) *GetChunkResponseBody
	GetData() *GetChunkResponseBodyData
	SetHttpStatusCode(v int32) *GetChunkResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetChunkResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetChunkResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetChunkResponseBody
	GetSuccess() *bool
}

type GetChunkResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The details of the chunk with the specified sequence number in the currently published generation of the asset.
	Data *GetChunkResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the data masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetChunkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetChunkResponseBody) GoString() string {
	return s.String()
}

func (s *GetChunkResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetChunkResponseBody) GetData() *GetChunkResponseBodyData {
	return s.Data
}

func (s *GetChunkResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetChunkResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetChunkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetChunkResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetChunkResponseBody) SetCode(v string) *GetChunkResponseBody {
	s.Code = &v
	return s
}

func (s *GetChunkResponseBody) SetData(v *GetChunkResponseBodyData) *GetChunkResponseBody {
	s.Data = v
	return s
}

func (s *GetChunkResponseBody) SetHttpStatusCode(v int32) *GetChunkResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetChunkResponseBody) SetMessage(v string) *GetChunkResponseBody {
	s.Message = &v
	return s
}

func (s *GetChunkResponseBody) SetRequestId(v string) *GetChunkResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetChunkResponseBody) SetSuccess(v bool) *GetChunkResponseBody {
	s.Success = &v
	return s
}

func (s *GetChunkResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetChunkResponseBodyData struct {
	// The asset to which the chunk belongs.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The 1-based logical sequence number within the published asset. Re-chunking may change the sequence number. You must pass back the chunkToken of this item when editing.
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
	// The opaque token to be passed back as-is during updates. It is verified against the current published result at the beginning of the request. An error is reported if the token has expired. After a pure enable or disable operation starts, the token does not follow new results of concurrent publishing. Do not parse or generate the token manually.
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
	// The location in the original file, following the EB positioning format, such as p.3 for PDF, s.2 for PPT, or the worksheet name for spreadsheets. The previous location is not returned when manual editing invalidates the mapping.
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

func (s GetChunkResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetChunkResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetChunkResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *GetChunkResponseBodyData) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *GetChunkResponseBodyData) GetChunkSize() *int32 {
	return s.ChunkSize
}

func (s *GetChunkResponseBodyData) GetChunkToken() *string {
	return s.ChunkToken
}

func (s *GetChunkResponseBodyData) GetContent() *string {
	return s.Content
}

func (s *GetChunkResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetChunkResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetChunkResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetChunkResponseBodyData) GetSourceLocation() *string {
	return s.SourceLocation
}

func (s *GetChunkResponseBodyData) GetTitlePath() *string {
	return s.TitlePath
}

func (s *GetChunkResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetChunkResponseBodyData) SetAssetId(v string) *GetChunkResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *GetChunkResponseBodyData) SetChunkSeq(v int32) *GetChunkResponseBodyData {
	s.ChunkSeq = &v
	return s
}

func (s *GetChunkResponseBodyData) SetChunkSize(v int32) *GetChunkResponseBodyData {
	s.ChunkSize = &v
	return s
}

func (s *GetChunkResponseBodyData) SetChunkToken(v string) *GetChunkResponseBodyData {
	s.ChunkToken = &v
	return s
}

func (s *GetChunkResponseBodyData) SetContent(v string) *GetChunkResponseBodyData {
	s.Content = &v
	return s
}

func (s *GetChunkResponseBodyData) SetCreatedAt(v string) *GetChunkResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetChunkResponseBodyData) SetEnabled(v bool) *GetChunkResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *GetChunkResponseBodyData) SetFileName(v string) *GetChunkResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetChunkResponseBodyData) SetSourceLocation(v string) *GetChunkResponseBodyData {
	s.SourceLocation = &v
	return s
}

func (s *GetChunkResponseBodyData) SetTitlePath(v string) *GetChunkResponseBodyData {
	s.TitlePath = &v
	return s
}

func (s *GetChunkResponseBodyData) SetUpdatedAt(v string) *GetChunkResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetChunkResponseBodyData) Validate() error {
	return dara.Validate(s)
}
