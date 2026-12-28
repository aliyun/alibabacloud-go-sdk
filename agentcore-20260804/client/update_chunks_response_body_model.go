// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateChunksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateChunksResponseBody
	GetCode() *string
	SetData(v *UpdateChunksResponseBodyData) *UpdateChunksResponseBody
	GetData() *UpdateChunksResponseBodyData
	SetHttpStatusCode(v int32) *UpdateChunksResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateChunksResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateChunksResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateChunksResponseBody
	GetSuccess() *bool
}

type UpdateChunksResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// A synchronous return value of COMPLETED indicates that the current write operation is complete, which does not change the original processing status of the asset. SUCCEEDED or FAILED is returned for each item. Partial success is allowed. Atomicity of the entire batch or inheritance of the current modification by concurrently published new results is not guaranteed. Polling is not required.
	Data *UpdateChunksResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The desensitized result description.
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
	// Indicates whether the request is successful. A value of true indicates that the request has been processed, but not that every item is successful. Check results and failedCount. A value of false indicates that the entire request is rejected due to token expiration or resource status.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateChunksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateChunksResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateChunksResponseBody) GetData() *UpdateChunksResponseBodyData {
	return s.Data
}

func (s *UpdateChunksResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateChunksResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateChunksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateChunksResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateChunksResponseBody) SetCode(v string) *UpdateChunksResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateChunksResponseBody) SetData(v *UpdateChunksResponseBodyData) *UpdateChunksResponseBody {
	s.Data = v
	return s
}

func (s *UpdateChunksResponseBody) SetHttpStatusCode(v int32) *UpdateChunksResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateChunksResponseBody) SetMessage(v string) *UpdateChunksResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateChunksResponseBody) SetRequestId(v string) *UpdateChunksResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateChunksResponseBody) SetSuccess(v bool) *UpdateChunksResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateChunksResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateChunksResponseBodyData struct {
	// The target asset for processing.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The item-by-item results returned by UpdateChunk or UpdateChunks. Synchronous enablement or disablement directly returns the final results. Asynchronous content editing returns the acceptance results, and idempotent replay returns the recorded request results. The current status of the document is queried by using GetAsset. GetAsset does not return this field. The item-by-item results are not represented by the top-level success of the operation.
	ChunkUpdate *UpdateChunksResponseBodyDataChunkUpdate `json:"chunkUpdate,omitempty" xml:"chunkUpdate,omitempty" type:"Struct"`
	// The target knowledge base.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The desensitized summary of the current processing error.
	LastError *UpdateChunksResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The availability of published results after considering disablement and tombstoning.
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// The acceptance or execution result of UpdateChunk or UpdateChunks. A synchronous response of COMPLETED for chunk enablement or disablement only indicates that the current write operation is complete, which does not change the original processing status of the asset. The acceptance and idempotent replay results of asynchronous content editing do not represent the current status of the document. Query the document status by using GetAsset.
	//
	// example:
	//
	// COMPLETED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The update time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The target workspace.
	//
	// example:
	//
	// ws-001
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s UpdateChunksResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateChunksResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *UpdateChunksResponseBodyData) GetChunkUpdate() *UpdateChunksResponseBodyDataChunkUpdate {
	return s.ChunkUpdate
}

func (s *UpdateChunksResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UpdateChunksResponseBodyData) GetLastError() *UpdateChunksResponseBodyDataLastError {
	return s.LastError
}

func (s *UpdateChunksResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *UpdateChunksResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateChunksResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateChunksResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateChunksResponseBodyData) SetAssetId(v string) *UpdateChunksResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *UpdateChunksResponseBodyData) SetChunkUpdate(v *UpdateChunksResponseBodyDataChunkUpdate) *UpdateChunksResponseBodyData {
	s.ChunkUpdate = v
	return s
}

func (s *UpdateChunksResponseBodyData) SetKnowledgeBaseId(v string) *UpdateChunksResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UpdateChunksResponseBodyData) SetLastError(v *UpdateChunksResponseBodyDataLastError) *UpdateChunksResponseBodyData {
	s.LastError = v
	return s
}

func (s *UpdateChunksResponseBodyData) SetPublishedResultAvailable(v bool) *UpdateChunksResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *UpdateChunksResponseBodyData) SetStatus(v string) *UpdateChunksResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateChunksResponseBodyData) SetUpdatedAt(v string) *UpdateChunksResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateChunksResponseBodyData) SetWorkspaceId(v string) *UpdateChunksResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateChunksResponseBodyData) Validate() error {
	if s.ChunkUpdate != nil {
		if err := s.ChunkUpdate.Validate(); err != nil {
			return err
		}
	}
	if s.LastError != nil {
		if err := s.LastError.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateChunksResponseBodyDataChunkUpdate struct {
	// Only asynchronous content editing returns the clientToken of the original UpdateChunk for idempotent retries. GetAsset does not receive or return clientToken. Pure enablement or disablement does not create asynchronous receipts. Reusing the same token for different parameters within the same asset returns IdempotencyConflict.
	//
	// example:
	//
	// chunk-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The reserved expiration time for idempotent result retention. This field is not currently output and is not used as the basis for document status queries or automatic retries.
	//
	// example:
	//
	// 2026-11-03T02:05:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The number of FAILED items in the current request. When asynchronous content editing is still ACCEPTED, 0 cannot be considered as a successful modification.
	//
	// example:
	//
	// 0
	FailedCount *int32 `json:"failedCount,omitempty" xml:"failedCount,omitempty"`
	// The item-by-item results of the current UpdateChunk or UpdateChunks request. Pure enablement or disablement synchronously returns SUCCEEDED or FAILED, and partial success is allowed for batches. Content editing first returns ACCEPTED, and idempotent replay may return recorded processing results. Whether the current document is complete is determined by the status in GetAsset. The item-by-item results are independent of the top-level success.
	Results []*UpdateChunksResponseBodyDataChunkUpdateResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The number of chunks submitted in the current request. The value is 1 for UpdateChunk, and 1 to 100 for UpdateChunks.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s UpdateChunksResponseBodyDataChunkUpdate) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksResponseBodyDataChunkUpdate) GoString() string {
	return s.String()
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) GetResults() []*UpdateChunksResponseBodyDataChunkUpdateResults {
	return s.Results
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) SetClientToken(v string) *UpdateChunksResponseBodyDataChunkUpdate {
	s.ClientToken = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) SetExpiresAt(v string) *UpdateChunksResponseBodyDataChunkUpdate {
	s.ExpiresAt = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) SetFailedCount(v int32) *UpdateChunksResponseBodyDataChunkUpdate {
	s.FailedCount = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) SetResults(v []*UpdateChunksResponseBodyDataChunkUpdateResults) *UpdateChunksResponseBodyDataChunkUpdate {
	s.Results = v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) SetTotalCount(v int32) *UpdateChunksResponseBodyDataChunkUpdate {
	s.TotalCount = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdate) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateChunksResponseBodyDataChunkUpdateResults struct {
	// The target sequence number for the current update.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// The desensitized reason for failure. It does not contain internal task, execution, or physical storage identifiers.
	//
	// example:
	//
	// The target chunk does not exist
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// ACCEPTED indicates that the content editing has been accepted but not completed. SUCCEEDED indicates that pure enablement or disablement has been written to the target determined at the start of the request, or the content editing has been published. It is not guaranteed that concurrently published new results inherit the enablement or disablement. FAILED indicates that the item is not completed.
	//
	// example:
	//
	// SUCCEEDED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// Indicates whether the item is executed successfully. Returned only in the final state. The value is true for SUCCEEDED and false for FAILED. This field is not returned for ACCEPTED, and an accepted state cannot be considered a successful write. This field is independent of the top-level success that indicates request acceptance or query success.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateChunksResponseBodyDataChunkUpdateResults) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksResponseBodyDataChunkUpdateResults) GoString() string {
	return s.String()
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) GetFailureReason() *string {
	return s.FailureReason
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) GetStatus() *string {
	return s.Status
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) SetChunkSeq(v int32) *UpdateChunksResponseBodyDataChunkUpdateResults {
	s.ChunkSeq = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) SetFailureReason(v string) *UpdateChunksResponseBodyDataChunkUpdateResults {
	s.FailureReason = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) SetStatus(v string) *UpdateChunksResponseBodyDataChunkUpdateResults {
	s.Status = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) SetSuccess(v bool) *UpdateChunksResponseBodyDataChunkUpdateResults {
	s.Success = &v
	return s
}

func (s *UpdateChunksResponseBodyDataChunkUpdateResults) Validate() error {
	return dara.Validate(s)
}

type UpdateChunksResponseBodyDataLastError struct {
	// The stable product error code. It does not return internal task identifiers, stacks, or storage addresses.
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The desensitized error summary that can be displayed to users.
	//
	// example:
	//
	// File parsing failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s UpdateChunksResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunksResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *UpdateChunksResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *UpdateChunksResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *UpdateChunksResponseBodyDataLastError) SetCode(v string) *UpdateChunksResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *UpdateChunksResponseBodyDataLastError) SetMessage(v string) *UpdateChunksResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *UpdateChunksResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}
