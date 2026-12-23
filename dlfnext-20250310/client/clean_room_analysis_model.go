// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomAnalysis interface {
	dara.Model
	String() string
	GoString() string
	SetAnalysisId(v string) *CleanRoomAnalysis
	GetAnalysisId() *string
	SetApprovalStatus(v string) *CleanRoomAnalysis
	GetApprovalStatus() *string
	SetCleanRoomId(v string) *CleanRoomAnalysis
	GetCleanRoomId() *string
	SetContent(v string) *CleanRoomAnalysis
	GetContent() *string
	SetContentSha256(v string) *CleanRoomAnalysis
	GetContentSha256() *string
	SetCreatedAt(v int64) *CleanRoomAnalysis
	GetCreatedAt() *int64
	SetCreatedBy(v string) *CleanRoomAnalysis
	GetCreatedBy() *string
	SetLatestRevision(v int32) *CleanRoomAnalysis
	GetLatestRevision() *int32
	SetName(v string) *CleanRoomAnalysis
	GetName() *string
	SetOutputs(v []*CleanRoomAnalysisOutput) *CleanRoomAnalysis
	GetOutputs() []*CleanRoomAnalysisOutput
	SetParameters(v []*CleanRoomAnalysisParameter) *CleanRoomAnalysis
	GetParameters() []*CleanRoomAnalysisParameter
	SetReferencedAssets(v []*string) *CleanRoomAnalysis
	GetReferencedAssets() []*string
	SetReviews(v []*CleanRoomReview) *CleanRoomAnalysis
	GetReviews() []*CleanRoomReview
	SetRunnerAlias(v string) *CleanRoomAnalysis
	GetRunnerAlias() *string
	SetRuntimeType(v string) *CleanRoomAnalysis
	GetRuntimeType() *string
	SetType(v string) *CleanRoomAnalysis
	GetType() *string
	SetUpdatedAt(v int64) *CleanRoomAnalysis
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *CleanRoomAnalysis
	GetUpdatedBy() *string
	SetUploaderAlias(v string) *CleanRoomAnalysis
	GetUploaderAlias() *string
}

type CleanRoomAnalysis struct {
	// 分析唯一标识，由服务端生成，格式为 cra- 加 UUID。
	//
	// example:
	//
	// cra-123e4567-e89b-12d3-a456-426614174000
	AnalysisId *string `json:"analysisId,omitempty" xml:"analysisId,omitempty"`
	// 最新版本的审批状态，取值：PENDING_REVIEW（待审批）、APPROVED（已批准）、REJECTED（已拒绝）、SUPERSEDED（已被新版本取代）。
	//
	// example:
	//
	// APPROVED
	ApprovalStatus *string `json:"approvalStatus,omitempty" xml:"approvalStatus,omitempty"`
	// 分析所属 Clean Room 的 ID。
	//
	// example:
	//
	// cr-123e4567-e89b-12d3-a456-426614174000
	CleanRoomId *string `json:"cleanRoomId,omitempty" xml:"cleanRoomId,omitempty"`
	// 最新版本的分析代码内容（敏感字段），仅 GetCleanRoomAnalysis 返回。
	//
	// example:
	//
	// SELECT a.city, COUNT(*) AS cnt FROM partner_a.users a JOIN partner_b.orders b ON a.uid = b.uid GROUP BY a.city
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 最新版本分析代码内容的 64 位小写十六进制 SHA-256 校验值。
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ContentSha256 *string `json:"contentSha256,omitempty" xml:"contentSha256,omitempty"`
	// 分析创建时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735689600000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 创建该分析的调用方主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// 当前最新修订版本号，从 1 开始递增，最多 10 个版本。
	//
	// example:
	//
	// 1
	LatestRevision *int32 `json:"latestRevision,omitempty" xml:"latestRevision,omitempty"`
	// 分析名称，在同一 Clean Room 内唯一，匹配 [A-Za-z][A-Za-z0-9_]{0,127}。
	//
	// example:
	//
	// daily_overlap_stats
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 最新版本声明的输出表定义，SQL 分析必须且仅声明 1 张输出表。
	Outputs []*CleanRoomAnalysisOutput `json:"outputs,omitempty" xml:"outputs,omitempty" type:"Repeated"`
	// 最新版本声明的可传入运行时参数定义，最多 50 个。
	Parameters []*CleanRoomAnalysisParameter `json:"parameters,omitempty" xml:"parameters,omitempty" type:"Repeated"`
	// 最新版本代码读取的资产列表，每项格式为 <参与方别名>.<资产别名>。
	ReferencedAssets []*string `json:"referencedAssets,omitempty" xml:"referencedAssets,omitempty" type:"Repeated"`
	// 最新版本收到的各参与方审批记录列表，仅 GetCleanRoomAnalysis 返回。
	Reviews []*CleanRoomReview `json:"reviews,omitempty" xml:"reviews,omitempty" type:"Repeated"`
	// 最新版本允许发起运行的唯一参与方别名。
	//
	// example:
	//
	// partner_a
	RunnerAlias *string `json:"runnerAlias,omitempty" xml:"runnerAlias,omitempty"`
	// 最新版本指定的计算运行时类型，当前取值：MANAGED_SANDBOX。
	//
	// example:
	//
	// MANAGED_SANDBOX
	RuntimeType *string `json:"runtimeType,omitempty" xml:"runtimeType,omitempty"`
	// 分析语言类型，当前取值：SQL。
	//
	// example:
	//
	// SQL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// 分析最近一次更新时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735693200000
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// 最近一次更新该分析的调用方主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	UpdatedBy *string `json:"updatedBy,omitempty" xml:"updatedBy,omitempty"`
	// 创建该分析的参与方别名。
	//
	// example:
	//
	// partner_a
	UploaderAlias *string `json:"uploaderAlias,omitempty" xml:"uploaderAlias,omitempty"`
}

func (s CleanRoomAnalysis) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomAnalysis) GoString() string {
	return s.String()
}

func (s *CleanRoomAnalysis) GetAnalysisId() *string {
	return s.AnalysisId
}

func (s *CleanRoomAnalysis) GetApprovalStatus() *string {
	return s.ApprovalStatus
}

func (s *CleanRoomAnalysis) GetCleanRoomId() *string {
	return s.CleanRoomId
}

func (s *CleanRoomAnalysis) GetContent() *string {
	return s.Content
}

func (s *CleanRoomAnalysis) GetContentSha256() *string {
	return s.ContentSha256
}

func (s *CleanRoomAnalysis) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CleanRoomAnalysis) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *CleanRoomAnalysis) GetLatestRevision() *int32 {
	return s.LatestRevision
}

func (s *CleanRoomAnalysis) GetName() *string {
	return s.Name
}

func (s *CleanRoomAnalysis) GetOutputs() []*CleanRoomAnalysisOutput {
	return s.Outputs
}

func (s *CleanRoomAnalysis) GetParameters() []*CleanRoomAnalysisParameter {
	return s.Parameters
}

func (s *CleanRoomAnalysis) GetReferencedAssets() []*string {
	return s.ReferencedAssets
}

func (s *CleanRoomAnalysis) GetReviews() []*CleanRoomReview {
	return s.Reviews
}

func (s *CleanRoomAnalysis) GetRunnerAlias() *string {
	return s.RunnerAlias
}

func (s *CleanRoomAnalysis) GetRuntimeType() *string {
	return s.RuntimeType
}

func (s *CleanRoomAnalysis) GetType() *string {
	return s.Type
}

func (s *CleanRoomAnalysis) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *CleanRoomAnalysis) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *CleanRoomAnalysis) GetUploaderAlias() *string {
	return s.UploaderAlias
}

func (s *CleanRoomAnalysis) SetAnalysisId(v string) *CleanRoomAnalysis {
	s.AnalysisId = &v
	return s
}

func (s *CleanRoomAnalysis) SetApprovalStatus(v string) *CleanRoomAnalysis {
	s.ApprovalStatus = &v
	return s
}

func (s *CleanRoomAnalysis) SetCleanRoomId(v string) *CleanRoomAnalysis {
	s.CleanRoomId = &v
	return s
}

func (s *CleanRoomAnalysis) SetContent(v string) *CleanRoomAnalysis {
	s.Content = &v
	return s
}

func (s *CleanRoomAnalysis) SetContentSha256(v string) *CleanRoomAnalysis {
	s.ContentSha256 = &v
	return s
}

func (s *CleanRoomAnalysis) SetCreatedAt(v int64) *CleanRoomAnalysis {
	s.CreatedAt = &v
	return s
}

func (s *CleanRoomAnalysis) SetCreatedBy(v string) *CleanRoomAnalysis {
	s.CreatedBy = &v
	return s
}

func (s *CleanRoomAnalysis) SetLatestRevision(v int32) *CleanRoomAnalysis {
	s.LatestRevision = &v
	return s
}

func (s *CleanRoomAnalysis) SetName(v string) *CleanRoomAnalysis {
	s.Name = &v
	return s
}

func (s *CleanRoomAnalysis) SetOutputs(v []*CleanRoomAnalysisOutput) *CleanRoomAnalysis {
	s.Outputs = v
	return s
}

func (s *CleanRoomAnalysis) SetParameters(v []*CleanRoomAnalysisParameter) *CleanRoomAnalysis {
	s.Parameters = v
	return s
}

func (s *CleanRoomAnalysis) SetReferencedAssets(v []*string) *CleanRoomAnalysis {
	s.ReferencedAssets = v
	return s
}

func (s *CleanRoomAnalysis) SetReviews(v []*CleanRoomReview) *CleanRoomAnalysis {
	s.Reviews = v
	return s
}

func (s *CleanRoomAnalysis) SetRunnerAlias(v string) *CleanRoomAnalysis {
	s.RunnerAlias = &v
	return s
}

func (s *CleanRoomAnalysis) SetRuntimeType(v string) *CleanRoomAnalysis {
	s.RuntimeType = &v
	return s
}

func (s *CleanRoomAnalysis) SetType(v string) *CleanRoomAnalysis {
	s.Type = &v
	return s
}

func (s *CleanRoomAnalysis) SetUpdatedAt(v int64) *CleanRoomAnalysis {
	s.UpdatedAt = &v
	return s
}

func (s *CleanRoomAnalysis) SetUpdatedBy(v string) *CleanRoomAnalysis {
	s.UpdatedBy = &v
	return s
}

func (s *CleanRoomAnalysis) SetUploaderAlias(v string) *CleanRoomAnalysis {
	s.UploaderAlias = &v
	return s
}

func (s *CleanRoomAnalysis) Validate() error {
	if s.Outputs != nil {
		for _, item := range s.Outputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Parameters != nil {
		for _, item := range s.Parameters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Reviews != nil {
		for _, item := range s.Reviews {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
