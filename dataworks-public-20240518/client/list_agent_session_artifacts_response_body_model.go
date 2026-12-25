// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentSessionArtifactsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJsonRpcResponse(v *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) *ListAgentSessionArtifactsResponseBody
	GetJsonRpcResponse() *ListAgentSessionArtifactsResponseBodyJsonRpcResponse
	SetRequestId(v string) *ListAgentSessionArtifactsResponseBody
	GetRequestId() *string
}

type ListAgentSessionArtifactsResponseBody struct {
	// The JSON-RPC response.
	JsonRpcResponse *ListAgentSessionArtifactsResponseBodyJsonRpcResponse `json:"JsonRpcResponse,omitempty" xml:"JsonRpcResponse,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 0000-ABCD-E****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAgentSessionArtifactsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionArtifactsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentSessionArtifactsResponseBody) GetJsonRpcResponse() *ListAgentSessionArtifactsResponseBodyJsonRpcResponse {
	return s.JsonRpcResponse
}

func (s *ListAgentSessionArtifactsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentSessionArtifactsResponseBody) SetJsonRpcResponse(v *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) *ListAgentSessionArtifactsResponseBody {
	s.JsonRpcResponse = v
	return s
}

func (s *ListAgentSessionArtifactsResponseBody) SetRequestId(v string) *ListAgentSessionArtifactsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBody) Validate() error {
	if s.JsonRpcResponse != nil {
		if err := s.JsonRpcResponse.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentSessionArtifactsResponseBodyJsonRpcResponse struct {
	// The ID passed in by the requester. The value is returned as-is.
	//
	// example:
	//
	// 28477817
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-RPC version. Fixed value: 2.0.
	//
	// example:
	//
	// 2.0
	Jsonrpc *string `json:"Jsonrpc,omitempty" xml:"Jsonrpc,omitempty"`
	// The pagination information of model artifacts.
	Result *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s ListAgentSessionArtifactsResponseBodyJsonRpcResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionArtifactsResponseBodyJsonRpcResponse) GoString() string {
	return s.String()
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) GetId() *string {
	return s.Id
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) GetResult() *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult {
	return s.Result
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) SetId(v string) *ListAgentSessionArtifactsResponseBodyJsonRpcResponse {
	s.Id = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) SetJsonrpc(v string) *ListAgentSessionArtifactsResponseBodyJsonRpcResponse {
	s.Jsonrpc = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) SetResult(v *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) *ListAgentSessionArtifactsResponseBodyJsonRpcResponse {
	s.Result = v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponse) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult struct {
	// The list of model artifacts.
	Artifacts []*ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The actual number of entries per page.
	//
	// example:
	//
	// 29
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next page. The value is null for the last page.
	//
	// example:
	//
	// CAESExFsbyH...
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) GoString() string {
	return s.String()
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) GetArtifacts() []*ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts {
	return s.Artifacts
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) SetArtifacts(v []*ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult {
	s.Artifacts = v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) SetMaxResults(v int32) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult {
	s.MaxResults = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) SetNextToken(v string) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult {
	s.NextToken = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResult) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts struct {
	// The stable artifact identifier, which remains unchanged for the same session and path. To download an artifact, pass SessionId and ArtifactPath to GetAgentSessionArtifactMeta and set IncludeDownloadUrl to true.
	//
	// example:
	//
	// artifact-example-id
	ArtifactId *string `json:"ArtifactId,omitempty" xml:"ArtifactId,omitempty"`
	// The name of the model artifact.
	//
	// example:
	//
	// mock_report.md
	ArtifactName *string `json:"ArtifactName,omitempty" xml:"ArtifactName,omitempty"`
	// The path of the model artifact.
	//
	// example:
	//
	// mock/mock_report.md
	ArtifactPath *string `json:"ArtifactPath,omitempty" xml:"ArtifactPath,omitempty"`
	// The type of the model artifact, typically a file extension.
	//
	// example:
	//
	// md
	ArtifactType *string `json:"ArtifactType,omitempty" xml:"ArtifactType,omitempty"`
	// The size of the original file in bytes.
	//
	// example:
	//
	// 71
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
}

func (s ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) GoString() string {
	return s.String()
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) GetArtifactId() *string {
	return s.ArtifactId
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) GetArtifactName() *string {
	return s.ArtifactName
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) GetArtifactPath() *string {
	return s.ArtifactPath
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) GetArtifactType() *string {
	return s.ArtifactType
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) GetFileSize() *int64 {
	return s.FileSize
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) SetArtifactId(v string) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts {
	s.ArtifactId = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) SetArtifactName(v string) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts {
	s.ArtifactName = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) SetArtifactPath(v string) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts {
	s.ArtifactPath = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) SetArtifactType(v string) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts {
	s.ArtifactType = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) SetFileSize(v int64) *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts {
	s.FileSize = &v
	return s
}

func (s *ListAgentSessionArtifactsResponseBodyJsonRpcResponseResultArtifacts) Validate() error {
	return dara.Validate(s)
}
