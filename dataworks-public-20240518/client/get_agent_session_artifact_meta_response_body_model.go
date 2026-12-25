// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSessionArtifactMetaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJsonRpcResponse(v *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) *GetAgentSessionArtifactMetaResponseBody
	GetJsonRpcResponse() *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse
	SetRequestId(v string) *GetAgentSessionArtifactMetaResponseBody
	GetRequestId() *string
}

type GetAgentSessionArtifactMetaResponseBody struct {
	// The JSON-RPC response result.
	JsonRpcResponse *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse `json:"JsonRpcResponse,omitempty" xml:"JsonRpcResponse,omitempty" type:"Struct"`
	// The `trace_id` of the request. You can use it to correlate with logs.
	//
	// example:
	//
	// CE70C54F-A3BD-5C19-88EF-2A7D3451C449
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAgentSessionArtifactMetaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionArtifactMetaResponseBody) GoString() string {
	return s.String()
}

func (s *GetAgentSessionArtifactMetaResponseBody) GetJsonRpcResponse() *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse {
	return s.JsonRpcResponse
}

func (s *GetAgentSessionArtifactMetaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAgentSessionArtifactMetaResponseBody) SetJsonRpcResponse(v *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) *GetAgentSessionArtifactMetaResponseBody {
	s.JsonRpcResponse = v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBody) SetRequestId(v string) *GetAgentSessionArtifactMetaResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBody) Validate() error {
	if s.JsonRpcResponse != nil {
		if err := s.JsonRpcResponse.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse struct {
	// The ID provided by the requester. This value is returned as-is.
	//
	// example:
	//
	// 300010555
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-RPC version. Fixed at 2.0.
	//
	// example:
	//
	// 2.0
	Jsonrpc *string `json:"Jsonrpc,omitempty" xml:"Jsonrpc,omitempty"`
	// The metadata of the model artifact.
	Result *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) GoString() string {
	return s.String()
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) GetId() *string {
	return s.Id
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) GetResult() *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	return s.Result
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) SetId(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse {
	s.Id = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) SetJsonrpc(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse {
	s.Jsonrpc = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) SetResult(v *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse {
	s.Result = v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponse) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult struct {
	// The artifact content.
	//
	// example:
	//
	// This is md content
	ArtifactContent *string `json:"ArtifactContent,omitempty" xml:"ArtifactContent,omitempty"`
	// The artifact ID, which is consistent with the artifact ID returned by ListAgentSessionArtifacts.
	//
	// example:
	//
	// artifact-example-id
	ArtifactId *string `json:"ArtifactId,omitempty" xml:"ArtifactId,omitempty"`
	// The artifact name.
	//
	// example:
	//
	// mock_report.md
	ArtifactName *string `json:"ArtifactName,omitempty" xml:"ArtifactName,omitempty"`
	// The artifact path.
	//
	// example:
	//
	// mock/mock_report.md
	ArtifactPath *string `json:"ArtifactPath,omitempty" xml:"ArtifactPath,omitempty"`
	// The artifact type, which is usually the file name extension.
	//
	// example:
	//
	// csv
	ArtifactType *string `json:"ArtifactType,omitempty" xml:"ArtifactType,omitempty"`
	// The temporary HTTPS download URL issued only when IncludeDownloadUrl is set to true. The URL is valid for 10 minutes. Request a new URL after it expires. Use the URL as is. Do not log or forward it.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/example.csv?signature=example
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The expiration time of the download URL in ISO 8601 format in UTC. This parameter is provided only when a download URL is returned.
	//
	// example:
	//
	// 2026-12-22T02:30:00Z
	DownloadUrlExpireTime *string `json:"DownloadUrlExpireTime,omitempty" xml:"DownloadUrlExpireTime,omitempty"`
	// The size of the original file, in bytes.
	//
	// example:
	//
	// 71
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
}

func (s GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GoString() string {
	return s.String()
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetArtifactContent() *string {
	return s.ArtifactContent
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetArtifactId() *string {
	return s.ArtifactId
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetArtifactName() *string {
	return s.ArtifactName
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetArtifactType() *string {
	return s.ArtifactType
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetDownloadUrlExpireTime() *string {
	return s.DownloadUrlExpireTime
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) GetFileSize() *int64 {
	return s.FileSize
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetArtifactContent(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.ArtifactContent = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetArtifactId(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.ArtifactId = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetArtifactName(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.ArtifactName = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetArtifactPath(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.ArtifactPath = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetArtifactType(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.ArtifactType = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetDownloadUrl(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.DownloadUrl = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetDownloadUrlExpireTime(v string) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.DownloadUrlExpireTime = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) SetFileSize(v int64) *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult {
	s.FileSize = &v
	return s
}

func (s *GetAgentSessionArtifactMetaResponseBodyJsonRpcResponseResult) Validate() error {
	return dara.Validate(s)
}
