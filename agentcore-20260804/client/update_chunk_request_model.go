// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateChunkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateChunkRequestBody) *UpdateChunkRequest
	GetBody() *UpdateChunkRequestBody
	SetClientToken(v string) *UpdateChunkRequest
	GetClientToken() *string
}

type UpdateChunkRequest struct {
	// You must provide the chunkToken and at least one of the content or enabled parameters.
	//
	// This parameter is required.
	Body *UpdateChunkRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// Required when modifying the content. It is used for idempotent retries of asynchronous editing and is not used as a query parameter for GetAsset. If the same token is used with different parameters, IdempotencyConflict is returned. This parameter can be omitted when only the enabled status is modified, and no asynchronous receipt is created.
	//
	// example:
	//
	// chunk-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateChunkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkRequest) GoString() string {
	return s.String()
}

func (s *UpdateChunkRequest) GetBody() *UpdateChunkRequestBody {
	return s.Body
}

func (s *UpdateChunkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateChunkRequest) SetBody(v *UpdateChunkRequestBody) *UpdateChunkRequest {
	s.Body = v
	return s
}

func (s *UpdateChunkRequest) SetClientToken(v string) *UpdateChunkRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateChunkRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateChunkRequestBody struct {
	// Pass back the chunkToken returned by GetChunk, ListChunks, or SearchKnowledgeBase as is. Do not parse or generate it yourself. If the token expires at the beginning of the request, Chunk.VersionConflict is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
	// Replaces the chunk content. The maximum length is 32,768 characters. Affected vectors are regenerated before a new generation is published. If this parameter is omitted, the original content is retained.
	//
	// example:
	//
	// Welcome to the product
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// Specifies whether to enable the chunk. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// Enabling or disabling only modifies the published results determined at the beginning of the request. New results published during this process are not followed. Indexes are synchronized asynchronously, which may cause a brief delay in retrieval. If this parameter is omitted, the original enabled status is retained.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateChunkRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateChunkRequestBody) GetChunkToken() *string {
	return s.ChunkToken
}

func (s *UpdateChunkRequestBody) GetContent() *string {
	return s.Content
}

func (s *UpdateChunkRequestBody) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateChunkRequestBody) SetChunkToken(v string) *UpdateChunkRequestBody {
	s.ChunkToken = &v
	return s
}

func (s *UpdateChunkRequestBody) SetContent(v string) *UpdateChunkRequestBody {
	s.Content = &v
	return s
}

func (s *UpdateChunkRequestBody) SetEnabled(v bool) *UpdateChunkRequestBody {
	s.Enabled = &v
	return s
}

func (s *UpdateChunkRequestBody) Validate() error {
	return dara.Validate(s)
}
