package svc

import (
	"gg-admin/rpc/k8sApi/internal/config"
	"github.com/zeromicro/go-zero/core/logx"
	"k8s.io/client-go/rest"

	"k8s.io/client-go/kubernetes"
)

type ServiceContext struct {
	Config       config.Config
	K8sClientset *kubernetes.Clientset
}

func NewServiceContext(c config.Config) *ServiceContext {
	k8sClientset := initK8sConfig()
	return &ServiceContext{
		Config:       c,
		K8sClientset: k8sClientset,
	}
}
func initK8sConfig() (clientset *kubernetes.Clientset) {
	// creates the in-cluster config
	config, err := rest.InClusterConfig()
	if err != nil {
		logx.Must(err)
	}
	// creates the clientset
	clientset, err = kubernetes.NewForConfig(config)
	if err != nil {
		logx.Must(err)
	}
	return
}
