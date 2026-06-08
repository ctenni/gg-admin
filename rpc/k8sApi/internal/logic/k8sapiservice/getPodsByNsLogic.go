package k8sapiservicelogic

import (
	"context"
	"gg-admin/rpc/k8sApi/internal/svc"
	"gg-admin/rpc/k8sApi/pb/k8sApiClient"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPodsByNsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPodsByNsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPodsByNsLogic {
	return &GetPodsByNsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetPodsByNsLogic) GetPodsByNs(in *k8sApiClient.GetPodsByNsReq) (resp *k8sApiClient.GetPodsByNsResp, err error) {
	resp = &k8sApiClient.GetPodsByNsResp{}
	list, err := l.svcCtx.K8sClientset.CoreV1().Pods(in.Namespace).List(context.TODO(), metav1.ListOptions{})
	for _, item := range list.Items {
		resp.Pods = append(resp.Pods, item.Name)
	}
	//_, err = l.svcCtx.K8sClientset.CoreV1().Pods("default").Get(context.TODO(), "example-123", metav1.GetOptions{})
	//if errors.IsNotFound(err) {
	//	fmt.Printf("Pod example-123 not found in default namespace\n")
	//} else if statusError, isStatus := err.(*errors.StatusError); isStatus {
	//	fmt.Printf("Error getting pod %v\n", statusError.ErrStatus.Message)
	//} else if err != nil {
	//	err = errorx.SERVER_COMMON_ERROR
	//} else {
	//	fmt.Printf("Found example-123 pod in default namespace\n")
	//}
	return
}
