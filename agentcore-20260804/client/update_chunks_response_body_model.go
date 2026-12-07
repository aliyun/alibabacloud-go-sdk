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
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 同步返回 COMPLETED 表示本次写入结束，不改变资产原有处理状态；逐项返回 SUCCEEDED 或 FAILED，允许部分成功，不保证整批原子性或并发发布的新结果继承本次修改。无需轮询。
	Data           *UpdateChunksResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	HttpStatusCode *int32                        `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	Message        *string                       `json:"message,omitempty" xml:"message,omitempty"`
	RequestId      *string                       `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// true 表示请求已处理，不表示每一项都成功；检查 results 和 failedCount。令牌过期或资源状态等整次拒绝时为 false。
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
	// 处理目标资产。
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// UpdateChunk 或 UpdateChunks 返回的逐项结果。同步启停直接返回最终结果；异步内容编辑返回受理结果，幂等重放返回已记录的请求结果。文档当前状态通过 GetAsset 查询，GetAsset 不返回此字段。逐项结果不由接口顶层 success 表示。
	ChunkUpdate *UpdateChunksResponseBodyDataChunkUpdate `json:"chunkUpdate,omitempty" xml:"chunkUpdate,omitempty" type:"Struct"`
	// 目标知识库。
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// 当前处理的脱敏错误摘要。
	LastError *UpdateChunksResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// 考虑禁用和墓碑后的已发布结果可用性。
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// UpdateChunk 或 UpdateChunks 的受理或执行结果；同步 Chunk 启停响应的 COMPLETED 仅表示本次写入结束，不改变资产原处理状态。异步内容编辑的受理和幂等重放结果不代表文档当前状态，文档状态通过 GetAsset 查询。
	//
	// example:
	//
	// PENDING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// ISO 8601 UTC 时间。
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// 目标工作空间。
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
	// 仅异步内容编辑返回原 UpdateChunk 的 clientToken，用于幂等重试；GetAsset 不接收或返回 clientToken。纯启停不创建异步回执。同一资产内不同参数复用同 token 返回 IdempotencyConflict。
	//
	// example:
	//
	// chunk-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
	// 预留的幂等结果保留截止时间，当前未输出；不作为文档状态查询或自动重试的依据。
	//
	// example:
	//
	// 2026-11-03T02:05:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// 本次 FAILED 项数量；异步内容编辑仍为 ACCEPTED 时，不能将 0 视为修改成功。
	//
	// example:
	//
	// 0
	FailedCount *int32 `json:"failedCount,omitempty" xml:"failedCount,omitempty"`
	// 本次 UpdateChunk 或 UpdateChunks 的逐项结果。纯启停同步返回 SUCCEEDED/FAILED，批量允许部分成功；内容编辑先返回 ACCEPTED，幂等重放可返回已记录的处理结果。当前文档是否完成通过 GetAsset 的 status 判断。逐项结果与顶层 success 独立。
	Results []*UpdateChunksResponseBodyDataChunkUpdateResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
	// 本次提交的 Chunk 数量；UpdateChunk 为 1，UpdateChunks 为 1 至 100。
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
	// 本次修改的目标序号。
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// 失败时的脱敏原因；不包含内部任务、执行或物理存储标识。
	//
	// example:
	//
	// 目标 Chunk 不存在。
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// ACCEPTED 表示内容编辑已受理但未完成；SUCCEEDED 表示纯启停已写入请求开始确定的目标或内容编辑已发布；不承诺并发发布的新结果继承启停。FAILED 表示该项未完成。
	//
	// example:
	//
	// ACCEPTED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 仅终态返回：SUCCEEDED 为 true，FAILED 为 false；ACCEPTED 时不返回，不能将已受理当成写入成功。与表示请求受理或查询成功的接口顶层 success 独立。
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
	// 稳定的产品错误码；不返回内部任务标识、堆栈或存储地址。
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 可向用户展示的脱敏错误摘要。
	//
	// example:
	//
	// 文件解析失败。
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
