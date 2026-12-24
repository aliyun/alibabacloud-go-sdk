// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateChunksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateChunksRequestBody) *UpdateChunksRequest
	GetBody() *UpdateChunksRequestBody
}

type UpdateChunksRequest struct {
	// A maximum of 100 items within the same asset.
	//
	// This parameter is required.
	Body *UpdateChunksRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpdateChunksRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksRequest) GoString() string {
	return s.String()
}

func (s *UpdateChunksRequest) GetBody() *UpdateChunksRequestBody {
	return s.Body
}

func (s *UpdateChunksRequest) SetBody(v *UpdateChunksRequestBody) *UpdateChunksRequest {
	s.Body = v
	return s
}

func (s *UpdateChunksRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateChunksRequestBody struct {
	// The list of chunks. 1 to 100 items are supported, and chunkSeq must be unique. All tokens are validated and write targets are fixed based on the published results read at the start of the request.
	//
	// This parameter is required.
	Chunks []*UpdateChunksRequestBodyChunks `json:"chunks,omitempty" xml:"chunks,omitempty" type:"Repeated"`
}

func (s UpdateChunksRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateChunksRequestBody) GetChunks() []*UpdateChunksRequestBodyChunks {
	return s.Chunks
}

func (s *UpdateChunksRequestBody) SetChunks(v []*UpdateChunksRequestBodyChunks) *UpdateChunksRequestBody {
	s.Chunks = v
	return s
}

func (s *UpdateChunksRequestBody) Validate() error {
	if s.Chunks != nil {
		for _, item := range s.Chunks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateChunksRequestBodyChunks struct {
	// The logical sequence number of the chunk within the asset, starting from 1. This number must be returned together with the chunkToken of the item.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// The chunk token returned by the query. Pass this value back as is. If the token has expired at the start of the request, Chunk.VersionConflict is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
	// Specifies whether to enable the chunk. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// Only the published results determined at the start of the request are modified. Indexes are synchronized asynchronously, and retrieval may experience brief delays.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateChunksRequestBodyChunks) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksRequestBodyChunks) GoString() string {
	return s.String()
}

func (s *UpdateChunksRequestBodyChunks) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *UpdateChunksRequestBodyChunks) GetChunkToken() *string {
	return s.ChunkToken
}

func (s *UpdateChunksRequestBodyChunks) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateChunksRequestBodyChunks) SetChunkSeq(v int32) *UpdateChunksRequestBodyChunks {
	s.ChunkSeq = &v
	return s
}

func (s *UpdateChunksRequestBodyChunks) SetChunkToken(v string) *UpdateChunksRequestBodyChunks {
	s.ChunkToken = &v
	return s
}

func (s *UpdateChunksRequestBodyChunks) SetEnabled(v bool) *UpdateChunksRequestBodyChunks {
	s.Enabled = &v
	return s
}

func (s *UpdateChunksRequestBodyChunks) Validate() error {
	return dara.Validate(s)
}
