// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateChunkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateChunkResponseBody
	GetCode() *string
	SetData(v *UpdateChunkResponseBodyData) *UpdateChunkResponseBody
	GetData() *UpdateChunkResponseBodyData
	SetHttpStatusCode(v int32) *UpdateChunkResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateChunkResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateChunkResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateChunkResponseBody
	GetSuccess() *bool
}

type UpdateChunkResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// For pure enable or disable operations, COMPLETED and the final state of each item are returned synchronously, indicating that the current write operation is complete. This does not change the original processing status of the asset or guarantee that concurrently published new results inherit the modifications. Polling is not required. When content is included, poll the current status of GetAsset until it reaches COMPLETED or FAILED. For failure reasons, see lastError. GetAsset does not accept clientToken or return chunkUpdate. ACCEPTED does not indicate completion.
	Data *UpdateChunkResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// Indicates whether the request was successfully processed or accepted. Valid values: true: The request was successfully processed or accepted. For pure enable or disable operations, check the final result of each item. For content editing, wait for the asynchronous final state. false: The request was rejected due to token expiration, authentication failure, or resource status issues.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateChunkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateChunkResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateChunkResponseBody) GetData() *UpdateChunkResponseBodyData {
	return s.Data
}

func (s *UpdateChunkResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateChunkResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateChunkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateChunkResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateChunkResponseBody) SetCode(v string) *UpdateChunkResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateChunkResponseBody) SetData(v *UpdateChunkResponseBodyData) *UpdateChunkResponseBody {
	s.Data = v
	return s
}

func (s *UpdateChunkResponseBody) SetHttpStatusCode(v int32) *UpdateChunkResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateChunkResponseBody) SetMessage(v string) *UpdateChunkResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateChunkResponseBody) SetRequestId(v string) *UpdateChunkResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateChunkResponseBody) SetSuccess(v bool) *UpdateChunkResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateChunkResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateChunkResponseBodyData struct {
	// The target asset for processing.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The itemized results returned by UpdateChunk or UpdateChunks. Synchronous enable or disable operations directly return the final results. Asynchronous content editing returns the acceptance results, and idempotent replays return the recorded request results. Query the current status of the document by calling GetAsset. GetAsset does not return this field. The itemized results are not represented by the top-level success parameter of the API operation.
	ChunkUpdate *UpdateChunkResponseBodyDataChunkUpdate `json:"chunkUpdate,omitempty" xml:"chunkUpdate,omitempty" type:"Struct"`
	// The target knowledge base.
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// The desensitized error summary of the current processing.
	LastError *UpdateChunkResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// The availability of published results after considering disabled and tombstoned states.
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// The acceptance or execution result of UpdateChunk or UpdateChunks. The COMPLETED status in the synchronous chunk enable or disable response only indicates that the current write operation is complete and does not change the original processing status of the asset. The acceptance and idempotent replay results of asynchronous content editing do not represent the current status of the document. Query the document status by calling GetAsset.
	//
	// example:
	//
	// PENDING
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

func (s UpdateChunkResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateChunkResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *UpdateChunkResponseBodyData) GetChunkUpdate() *UpdateChunkResponseBodyDataChunkUpdate {
	return s.ChunkUpdate
}

func (s *UpdateChunkResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UpdateChunkResponseBodyData) GetLastError() *UpdateChunkResponseBodyDataLastError {
	return s.LastError
}

func (s *UpdateChunkResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *UpdateChunkResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UpdateChunkResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UpdateChunkResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UpdateChunkResponseBodyData) SetAssetId(v string) *UpdateChunkResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *UpdateChunkResponseBodyData) SetChunkUpdate(v *UpdateChunkResponseBodyDataChunkUpdate) *UpdateChunkResponseBodyData {
	s.ChunkUpdate = v
	return s
}

func (s *UpdateChunkResponseBodyData) SetKnowledgeBaseId(v string) *UpdateChunkResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UpdateChunkResponseBodyData) SetLastError(v *UpdateChunkResponseBodyDataLastError) *UpdateChunkResponseBodyData {
	s.LastError = v
	return s
}

func (s *UpdateChunkResponseBodyData) SetPublishedResultAvailable(v bool) *UpdateChunkResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *UpdateChunkResponseBodyData) SetStatus(v string) *UpdateChunkResponseBodyData {
	s.Status = &v
	return s
}

func (s *UpdateChunkResponseBodyData) SetUpdatedAt(v string) *UpdateChunkResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UpdateChunkResponseBodyData) SetWorkspaceId(v string) *UpdateChunkResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UpdateChunkResponseBodyData) Validate() error {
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

type UpdateChunkResponseBodyDataChunkUpdate struct {
	// The clientToken of the original UpdateChunk operation. This is returned only for asynchronous content editing and is used for idempotent retries. GetAsset does not accept or return clientToken. Pure enable or disable operations do not create asynchronous receipts. If the same token is reused with different parameters within the same asset, IdempotencyConflict is returned.
	//
	// example:
	//
	// chunk-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// The reserved expiration time for idempotent result retention. This field is not currently output and is not used as a basis for document status queries or automatic retries.
	//
	// example:
	//
	// 2026-11-03T02:05:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The number of failed items in this request. When asynchronous content editing is still in the ACCEPTED state, a value of 0 does not indicate that the modification was successful.
	//
	// example:
	//
	// 0
	FailedCount *int32 `json:"failedCount,omitempty" xml:"failedCount,omitempty"`
	// The itemized results of the current UpdateChunk or UpdateChunks operation. Synchronous enable or disable operations return SUCCEEDED or FAILED, and batch operations allow partial success. Content editing first returns ACCEPTED, and idempotent replays may return recorded processing results. Determine whether the current document is complete by checking the status returned by GetAsset. The itemized results are independent of the top-level success parameter.
	Results []*UpdateChunkResponseBodyDataChunkUpdateResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// The number of chunks submitted in this request. The value is 1 for UpdateChunk, and 1 to 100 for UpdateChunks.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s UpdateChunkResponseBodyDataChunkUpdate) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkResponseBodyDataChunkUpdate) GoString() string {
	return s.String()
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) GetResults() []*UpdateChunkResponseBodyDataChunkUpdateResults {
	return s.Results
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) SetClientToken(v string) *UpdateChunkResponseBodyDataChunkUpdate {
	s.ClientToken = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) SetExpiresAt(v string) *UpdateChunkResponseBodyDataChunkUpdate {
	s.ExpiresAt = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) SetFailedCount(v int32) *UpdateChunkResponseBodyDataChunkUpdate {
	s.FailedCount = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) SetResults(v []*UpdateChunkResponseBodyDataChunkUpdateResults) *UpdateChunkResponseBodyDataChunkUpdate {
	s.Results = v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) SetTotalCount(v int32) *UpdateChunkResponseBodyDataChunkUpdate {
	s.TotalCount = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdate) Validate() error {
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

type UpdateChunkResponseBodyDataChunkUpdateResults struct {
	// The target sequence number for this modification.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// The desensitized reason for the failure. This does not include internal task, execution, or physical storage identifiers.
	//
	// example:
	//
	// The target chunk does not exist
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// The status of the item. ACCEPTED indicates that the content editing has been accepted but not completed. SUCCEEDED indicates that the pure enable or disable operation has been written to the target determined at the beginning of the request, or the content editing has been published. It is not guaranteed that concurrently published new results will inherit the enable or disable operations. FAILED indicates that the item was not completed.
	//
	// example:
	//
	// ACCEPTED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// Indicates whether the item was executed successfully. This is returned only in the final state: true for SUCCEEDED, and false for FAILED. This is not returned for ACCEPTED. An accepted state cannot be treated as a successful write. This parameter is independent of the top-level success parameter, which indicates whether the request was accepted or queried successfully.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateChunkResponseBodyDataChunkUpdateResults) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkResponseBodyDataChunkUpdateResults) GoString() string {
	return s.String()
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) GetFailureReason() *string {
	return s.FailureReason
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) GetStatus() *string {
	return s.Status
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) SetChunkSeq(v int32) *UpdateChunkResponseBodyDataChunkUpdateResults {
	s.ChunkSeq = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) SetFailureReason(v string) *UpdateChunkResponseBodyDataChunkUpdateResults {
	s.FailureReason = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) SetStatus(v string) *UpdateChunkResponseBodyDataChunkUpdateResults {
	s.Status = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) SetSuccess(v bool) *UpdateChunkResponseBodyDataChunkUpdateResults {
	s.Success = &v
	return s
}

func (s *UpdateChunkResponseBodyDataChunkUpdateResults) Validate() error {
	return dara.Validate(s)
}

type UpdateChunkResponseBodyDataLastError struct {
	// The stable product error code. This does not return internal task identifiers, stack traces, or storage addresses.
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

func (s UpdateChunkResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s UpdateChunkResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *UpdateChunkResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *UpdateChunkResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *UpdateChunkResponseBodyDataLastError) SetCode(v string) *UpdateChunkResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *UpdateChunkResponseBodyDataLastError) SetMessage(v string) *UpdateChunkResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *UpdateChunkResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}
