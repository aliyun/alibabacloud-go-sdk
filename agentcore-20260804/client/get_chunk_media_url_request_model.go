// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetChunkMediaUrlRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMediaToken(v string) *GetChunkMediaUrlRequest
	GetMediaToken() *string
	SetMediaVariant(v string) *GetChunkMediaUrlRequest
	GetMediaVariant() *string
}

type GetChunkMediaUrlRequest struct {
	// The media access token. Pass the mediaToken returned during chunk retrieval or query exactly as it is. Pass only one non-empty value with a maximum length of 512 characters. The token is valid for 15 minutes. After it expires, retrieve or query the chunk again. Do not pass the chunkToken used for editing chunks.
	//
	// This parameter is required.
	//
	// example:
	//
	// ev1.asset-example.1.1797387240.****
	MediaToken *string `json:"mediaToken,omitempty" xml:"mediaToken,omitempty"`
	// The media format to download. This parameter is optional. If specified, only one uppercase value is allowed.
	//
	// - `IMAGE`: Applicable to image chunks. Returns an image by default.
	//
	// - `CLIP`: Applicable to audio and video chunks. Returns an audio or video clip by default.
	//
	// - `FRAME`: Applicable only to video chunks with representative frames. Returns a representative frame image, which may not correspond to the exact timestamp of the search hit.
	//
	// If the specified media format does not match the chunk type, or if no representative frame is available for the video clip when `FRAME` is requested, the operation returns `404 Resource.NotFound`.
	//
	// example:
	//
	// FRAME
	MediaVariant *string `json:"mediaVariant,omitempty" xml:"mediaVariant,omitempty"`
}

func (s GetChunkMediaUrlRequest) String() string {
	return dara.Prettify(s)
}

func (s GetChunkMediaUrlRequest) GoString() string {
	return s.String()
}

func (s *GetChunkMediaUrlRequest) GetMediaToken() *string {
	return s.MediaToken
}

func (s *GetChunkMediaUrlRequest) GetMediaVariant() *string {
	return s.MediaVariant
}

func (s *GetChunkMediaUrlRequest) SetMediaToken(v string) *GetChunkMediaUrlRequest {
	s.MediaToken = &v
	return s
}

func (s *GetChunkMediaUrlRequest) SetMediaVariant(v string) *GetChunkMediaUrlRequest {
	s.MediaVariant = &v
	return s
}

func (s *GetChunkMediaUrlRequest) Validate() error {
	return dara.Validate(s)
}
