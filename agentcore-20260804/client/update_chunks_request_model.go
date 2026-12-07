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
	// 同一资产内最多 100 条。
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
	// 1 至 100 项，chunkSeq 不得重复。按请求开始读取的已发布结果校验所有令牌并固定写入目标。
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
	// This parameter is required.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// 原样回传查询返回的 chunkToken，请求开始已过期返回 Chunk.VersionConflict。
	//
	// This parameter is required.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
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
