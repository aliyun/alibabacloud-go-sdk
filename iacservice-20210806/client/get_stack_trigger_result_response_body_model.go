// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStackTriggerResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetStackTriggerResultResponseBody
	GetRequestId() *string
	SetStackResult(v *GetStackTriggerResultResponseBodyStackResult) *GetStackTriggerResultResponseBody
	GetStackResult() *GetStackTriggerResultResponseBodyStackResult
	SetTriggerId(v string) *GetStackTriggerResultResponseBody
	GetTriggerId() *string
}

type GetStackTriggerResultResponseBody struct {
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// B39B62C5-3A20-5AA3-8A1C-DBCFD50C9142
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The execution results of the specified stack in the current trigger operation.
	StackResult *GetStackTriggerResultResponseBodyStackResult `json:"stackResult,omitempty" xml:"stackResult,omitempty" type:"Struct"`
	// The ID of the trigger operation. This ID is used together with the stack ID to query the execution results.
	//
	// example:
	//
	// event-as151av2iadc5f6c2k0****
	TriggerId *string `json:"triggerId,omitempty" xml:"triggerId,omitempty"`
}

func (s GetStackTriggerResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStackTriggerResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetStackTriggerResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStackTriggerResultResponseBody) GetStackResult() *GetStackTriggerResultResponseBodyStackResult {
	return s.StackResult
}

func (s *GetStackTriggerResultResponseBody) GetTriggerId() *string {
	return s.TriggerId
}

func (s *GetStackTriggerResultResponseBody) SetRequestId(v string) *GetStackTriggerResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStackTriggerResultResponseBody) SetStackResult(v *GetStackTriggerResultResponseBodyStackResult) *GetStackTriggerResultResponseBody {
	s.StackResult = v
	return s
}

func (s *GetStackTriggerResultResponseBody) SetTriggerId(v string) *GetStackTriggerResultResponseBody {
	s.TriggerId = &v
	return s
}

func (s *GetStackTriggerResultResponseBody) Validate() error {
	if s.StackResult != nil {
		if err := s.StackResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetStackTriggerResultResponseBodyStackResult struct {
	// The list of deployment details for the current stack. This list may be empty if the deployment records have not been generated.
	Deployments []*GetStackTriggerResultResponseBodyStackResultDeployments `json:"deployments,omitempty" xml:"deployments,omitempty" type:"Repeated"`
	// The error code returned when the execution of the current stack fails. For example, `StackDeployment.NotFound` may be returned if no deployment records are found.
	//
	// example:
	//
	// StackDeployment.NotFound
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The description of the execution results for the current stack. If the execution fails, you can troubleshoot the cause by checking the error code and deployment details.
	//
	// example:
	//
	// Stack execution failed
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The ID of the stack. You must use the stack ID specified during the trigger operation to query the results.
	//
	// example:
	//
	// stack-as151av2iacootes2k0****
	StackId *string `json:"stackId,omitempty" xml:"stackId,omitempty"`
	// The name of the stack.
	//
	// example:
	//
	// demo-stack
	StackName *string `json:"stackName,omitempty" xml:"stackName,omitempty"`
	// The execution status of the current stack. For example, `Waiting` indicates that the execution is pending, `Deploying` indicates that the execution is in progress, `Deployed` indicates that the current operation is complete, and `Errored` indicates that the execution failed. `Deployed` may also be returned when a plan is complete. Check the deployment details to determine whether the resource changes have been executed.
	//
	// example:
	//
	// Deployed
	StackStatus *string `json:"stackStatus,omitempty" xml:"stackStatus,omitempty"`
	// The overall status of the trigger event. For example, `Running` indicates that the event continues to execute, `Success` indicates success, `Errored` indicates that the event failed, and `Canceled` indicates that the event was canceled. This field may not be returned for a historical record.
	//
	// example:
	//
	// Success
	TriggeredStatus *string `json:"triggeredStatus,omitempty" xml:"triggeredStatus,omitempty"`
}

func (s GetStackTriggerResultResponseBodyStackResult) String() string {
	return dara.Prettify(s)
}

func (s GetStackTriggerResultResponseBodyStackResult) GoString() string {
	return s.String()
}

func (s *GetStackTriggerResultResponseBodyStackResult) GetDeployments() []*GetStackTriggerResultResponseBodyStackResultDeployments {
	return s.Deployments
}

func (s *GetStackTriggerResultResponseBodyStackResult) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetStackTriggerResultResponseBodyStackResult) GetMessage() *string {
	return s.Message
}

func (s *GetStackTriggerResultResponseBodyStackResult) GetStackId() *string {
	return s.StackId
}

func (s *GetStackTriggerResultResponseBodyStackResult) GetStackName() *string {
	return s.StackName
}

func (s *GetStackTriggerResultResponseBodyStackResult) GetStackStatus() *string {
	return s.StackStatus
}

func (s *GetStackTriggerResultResponseBodyStackResult) GetTriggeredStatus() *string {
	return s.TriggeredStatus
}

func (s *GetStackTriggerResultResponseBodyStackResult) SetDeployments(v []*GetStackTriggerResultResponseBodyStackResultDeployments) *GetStackTriggerResultResponseBodyStackResult {
	s.Deployments = v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResult) SetErrorCode(v string) *GetStackTriggerResultResponseBodyStackResult {
	s.ErrorCode = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResult) SetMessage(v string) *GetStackTriggerResultResponseBodyStackResult {
	s.Message = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResult) SetStackId(v string) *GetStackTriggerResultResponseBodyStackResult {
	s.StackId = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResult) SetStackName(v string) *GetStackTriggerResultResponseBodyStackResult {
	s.StackName = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResult) SetStackStatus(v string) *GetStackTriggerResultResponseBodyStackResult {
	s.StackStatus = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResult) SetTriggeredStatus(v string) *GetStackTriggerResultResponseBodyStackResult {
	s.TriggeredStatus = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResult) Validate() error {
	if s.Deployments != nil {
		for _, item := range s.Deployments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetStackTriggerResultResponseBodyStackResultDeployments struct {
	// The name of the deployment.
	//
	// example:
	//
	// production
	DeploymentName *string `json:"deploymentName,omitempty" xml:"deploymentName,omitempty"`
	// The execution results or failure cause returned by the job.
	//
	// example:
	//
	// Plan: 1 to add, 0 to change, 0 to destroy.
	JobResult *string `json:"jobResult,omitempty" xml:"jobResult,omitempty"`
	// The job status corresponding to the deployment. For example, `Planning` indicates that a plan is being generated, `Planned` indicates that the plan has been generated, and `Applied` indicates that the changes have been applied.
	//
	// example:
	//
	// Planned
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The URL used to view the execution details of the deployment.
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetStackTriggerResultResponseBodyStackResultDeployments) String() string {
	return dara.Prettify(s)
}

func (s GetStackTriggerResultResponseBodyStackResultDeployments) GoString() string {
	return s.String()
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) GetDeploymentName() *string {
	return s.DeploymentName
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) GetJobResult() *string {
	return s.JobResult
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) GetStatus() *string {
	return s.Status
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) GetUrl() *string {
	return s.Url
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) SetDeploymentName(v string) *GetStackTriggerResultResponseBodyStackResultDeployments {
	s.DeploymentName = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) SetJobResult(v string) *GetStackTriggerResultResponseBodyStackResultDeployments {
	s.JobResult = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) SetStatus(v string) *GetStackTriggerResultResponseBodyStackResultDeployments {
	s.Status = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) SetUrl(v string) *GetStackTriggerResultResponseBodyStackResultDeployments {
	s.Url = &v
	return s
}

func (s *GetStackTriggerResultResponseBodyStackResultDeployments) Validate() error {
	return dara.Validate(s)
}
