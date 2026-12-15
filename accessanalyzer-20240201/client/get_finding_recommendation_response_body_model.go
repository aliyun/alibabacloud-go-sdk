// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingRecommendationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCompletedTime(v string) *GetFindingRecommendationResponseBody
	GetCompletedTime() *string
	SetError(v *GetFindingRecommendationResponseBodyError) *GetFindingRecommendationResponseBody
	GetError() *GetFindingRecommendationResponseBodyError
	SetNextToken(v string) *GetFindingRecommendationResponseBody
	GetNextToken() *string
	SetRecommendationType(v string) *GetFindingRecommendationResponseBody
	GetRecommendationType() *string
	SetRecommendedSteps(v []*GetFindingRecommendationResponseBodyRecommendedSteps) *GetFindingRecommendationResponseBody
	GetRecommendedSteps() []*GetFindingRecommendationResponseBodyRecommendedSteps
	SetRequestId(v string) *GetFindingRecommendationResponseBody
	GetRequestId() *string
	SetResourceArn(v string) *GetFindingRecommendationResponseBody
	GetResourceArn() *string
	SetStartedTime(v string) *GetFindingRecommendationResponseBody
	GetStartedTime() *string
	SetStatus(v string) *GetFindingRecommendationResponseBody
	GetStatus() *string
}

type GetFindingRecommendationResponseBody struct {
	// The time when the recommendation was completed.
	//
	// example:
	//
	// 2024-03-01T10:00:05Z16Z
	CompletedTime *string `json:"CompletedTime,omitempty" xml:"CompletedTime,omitempty"`
	// The error message of the recommendation fault.
	Error *GetFindingRecommendationResponseBodyError `json:"Error,omitempty" xml:"Error,omitempty" type:"Struct"`
	// The pagination token. This value is returned when more steps are available and can be used in the next request.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The type of the recommendation.
	//
	// example:
	//
	// OverPrivilegedRecommendation
	RecommendationType *string `json:"RecommendationType,omitempty" xml:"RecommendationType,omitempty"`
	// The list of recommended steps.
	RecommendedSteps []*GetFindingRecommendationResponseBodyRecommendedSteps `json:"RecommendedSteps,omitempty" xml:"RecommendedSteps,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ARN of the resource analyzed in the finding.
	//
	// example:
	//
	// acs:ram::1234567890:user/testuser
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
	// The time when the recommendation was generated. The time is in ISO 8601 format and in UTC.
	//
	// example:
	//
	// 2024-03-01T10:00:00Z
	StartedTime *string `json:"StartedTime,omitempty" xml:"StartedTime,omitempty"`
	// The current status of the governance recommendation.
	//
	// example:
	//
	// SUCCEEDED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetFindingRecommendationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetFindingRecommendationResponseBody) GoString() string {
	return s.String()
}

func (s *GetFindingRecommendationResponseBody) GetCompletedTime() *string {
	return s.CompletedTime
}

func (s *GetFindingRecommendationResponseBody) GetError() *GetFindingRecommendationResponseBodyError {
	return s.Error
}

func (s *GetFindingRecommendationResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *GetFindingRecommendationResponseBody) GetRecommendationType() *string {
	return s.RecommendationType
}

func (s *GetFindingRecommendationResponseBody) GetRecommendedSteps() []*GetFindingRecommendationResponseBodyRecommendedSteps {
	return s.RecommendedSteps
}

func (s *GetFindingRecommendationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetFindingRecommendationResponseBody) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *GetFindingRecommendationResponseBody) GetStartedTime() *string {
	return s.StartedTime
}

func (s *GetFindingRecommendationResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetFindingRecommendationResponseBody) SetCompletedTime(v string) *GetFindingRecommendationResponseBody {
	s.CompletedTime = &v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetError(v *GetFindingRecommendationResponseBodyError) *GetFindingRecommendationResponseBody {
	s.Error = v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetNextToken(v string) *GetFindingRecommendationResponseBody {
	s.NextToken = &v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetRecommendationType(v string) *GetFindingRecommendationResponseBody {
	s.RecommendationType = &v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetRecommendedSteps(v []*GetFindingRecommendationResponseBodyRecommendedSteps) *GetFindingRecommendationResponseBody {
	s.RecommendedSteps = v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetRequestId(v string) *GetFindingRecommendationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetResourceArn(v string) *GetFindingRecommendationResponseBody {
	s.ResourceArn = &v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetStartedTime(v string) *GetFindingRecommendationResponseBody {
	s.StartedTime = &v
	return s
}

func (s *GetFindingRecommendationResponseBody) SetStatus(v string) *GetFindingRecommendationResponseBody {
	s.Status = &v
	return s
}

func (s *GetFindingRecommendationResponseBody) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	if s.RecommendedSteps != nil {
		for _, item := range s.RecommendedSteps {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetFindingRecommendationResponseBodyError struct {
	// The error code.
	//
	// example:
	//
	// InternalError
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// The request processing has failed due to some unknown error.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
}

func (s GetFindingRecommendationResponseBodyError) String() string {
	return dara.Prettify(s)
}

func (s GetFindingRecommendationResponseBodyError) GoString() string {
	return s.String()
}

func (s *GetFindingRecommendationResponseBodyError) GetCode() *string {
	return s.Code
}

func (s *GetFindingRecommendationResponseBodyError) GetMessage() *string {
	return s.Message
}

func (s *GetFindingRecommendationResponseBodyError) SetCode(v string) *GetFindingRecommendationResponseBodyError {
	s.Code = &v
	return s
}

func (s *GetFindingRecommendationResponseBodyError) SetMessage(v string) *GetFindingRecommendationResponseBodyError {
	s.Message = &v
	return s
}

func (s *GetFindingRecommendationResponseBodyError) Validate() error {
	return dara.Validate(s)
}

type GetFindingRecommendationResponseBodyRecommendedSteps struct {
	// The details of the recommended step for over-privileged access.
	OverPrivilegedRecommendedStep *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep `json:"OverPrivilegedRecommendedStep,omitempty" xml:"OverPrivilegedRecommendedStep,omitempty" type:"Struct"`
}

func (s GetFindingRecommendationResponseBodyRecommendedSteps) String() string {
	return dara.Prettify(s)
}

func (s GetFindingRecommendationResponseBodyRecommendedSteps) GoString() string {
	return s.String()
}

func (s *GetFindingRecommendationResponseBodyRecommendedSteps) GetOverPrivilegedRecommendedStep() *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep {
	return s.OverPrivilegedRecommendedStep
}

func (s *GetFindingRecommendationResponseBodyRecommendedSteps) SetOverPrivilegedRecommendedStep(v *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) *GetFindingRecommendationResponseBodyRecommendedSteps {
	s.OverPrivilegedRecommendedStep = v
	return s
}

func (s *GetFindingRecommendationResponseBodyRecommendedSteps) Validate() error {
	if s.OverPrivilegedRecommendedStep != nil {
		if err := s.OverPrivilegedRecommendedStep.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep struct {
	// The ARN of the currently attached policy.
	//
	// example:
	//
	// acs:ram::system:policy/AliyunOSSFullAccess
	PolicyArn *string `json:"PolicyArn,omitempty" xml:"PolicyArn,omitempty"`
	// The list of authorization scopes for the current policy.
	PolicyAttachedScopes []*string `json:"PolicyAttachedScopes,omitempty" xml:"PolicyAttachedScopes,omitempty" type:"Repeated"`
	// The time when the policy was last modified. The time is in ISO 8601 format and in UTC.
	//
	// example:
	//
	// 2022-01-01T00:00:00Z
	PolicyUpdateTime *string `json:"PolicyUpdateTime,omitempty" xml:"PolicyUpdateTime,omitempty"`
	// The recommended action. Valid values: DETACH_POLICY, ATTACH_POLICY.
	//
	// example:
	//
	// DETACH_POLICY
	RecommendedAction *string `json:"RecommendedAction,omitempty" xml:"RecommendedAction,omitempty"`
	// The ARN of the recommended access policy to grant.
	//
	// example:
	//
	// acs:ram::1234567890:policy/RecommendedPolicy
	RecommendedPolicyArn *string `json:"RecommendedPolicyArn,omitempty" xml:"RecommendedPolicyArn,omitempty"`
	// The list of authorization scopes for the recommended new policy.
	RecommendedPolicyAttachedScopes []*string `json:"RecommendedPolicyAttachedScopes,omitempty" xml:"RecommendedPolicyAttachedScopes,omitempty" type:"Repeated"`
}

func (s GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) String() string {
	return dara.Prettify(s)
}

func (s GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) GoString() string {
	return s.String()
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) GetPolicyArn() *string {
	return s.PolicyArn
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) GetPolicyAttachedScopes() []*string {
	return s.PolicyAttachedScopes
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) GetPolicyUpdateTime() *string {
	return s.PolicyUpdateTime
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) GetRecommendedAction() *string {
	return s.RecommendedAction
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) GetRecommendedPolicyArn() *string {
	return s.RecommendedPolicyArn
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) GetRecommendedPolicyAttachedScopes() []*string {
	return s.RecommendedPolicyAttachedScopes
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) SetPolicyArn(v string) *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep {
	s.PolicyArn = &v
	return s
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) SetPolicyAttachedScopes(v []*string) *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep {
	s.PolicyAttachedScopes = v
	return s
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) SetPolicyUpdateTime(v string) *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep {
	s.PolicyUpdateTime = &v
	return s
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) SetRecommendedAction(v string) *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep {
	s.RecommendedAction = &v
	return s
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) SetRecommendedPolicyArn(v string) *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep {
	s.RecommendedPolicyArn = &v
	return s
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) SetRecommendedPolicyAttachedScopes(v []*string) *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep {
	s.RecommendedPolicyAttachedScopes = v
	return s
}

func (s *GetFindingRecommendationResponseBodyRecommendedStepsOverPrivilegedRecommendedStep) Validate() error {
	return dara.Validate(s)
}
