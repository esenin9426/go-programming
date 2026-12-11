---
title: client-go и операторы
description: Доступ к API Kubernetes из Go, информеры, контроллеры и операторы на controller-runtime.
---

Kubernetes API — это REST, а официальный клиент [`k8s.io/client-go`](https://github.com/kubernetes/client-go) — тот же код, на котором работает `kubectl`.

## Подключение

```go
import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func clientset() (*kubernetes.Clientset, error) {
	cfg, err := rest.InClusterConfig() // внутри пода: ServiceAccount
	if err != nil {
		cfg, err = clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile) // ~/.kube/config
		if err != nil {
			return nil, err
		}
	}
	return kubernetes.NewForConfig(cfg)
}
```

## Чтение и изменение ресурсов

```go
cs, _ := clientset()
pods, err := cs.CoreV1().Pods("default").List(ctx, metav1.ListOptions{LabelSelector: "app=shortener"})
for _, p := range pods.Items {
	fmt.Println(p.Name, p.Status.Phase)
}

// Масштабирование Deployment
scale, _ := cs.AppsV1().Deployments("default").GetScale(ctx, "shortener", metav1.GetOptions{})
scale.Spec.Replicas = 5
_, err = cs.AppsV1().Deployments("default").UpdateScale(ctx, "shortener", scale, metav1.UpdateOptions{})
```

Права пода задаются через RBAC: `ServiceAccount` + `Role` + `RoleBinding`. Давайте минимально необходимые.

## Информеры: следить, а не опрашивать

Информер держит локальный кэш ресурсов и вызывает обработчики при изменениях (через watch API), не нагружая API-сервер опросами:

```go
factory := informers.NewSharedInformerFactory(cs, 30*time.Second)
podInformer := factory.Core().V1().Pods().Informer()
podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
	UpdateFunc: func(_, obj any) {
		p := obj.(*corev1.Pod)
		for _, st := range p.Status.ContainerStatuses {
			if st.LastTerminationState.Terminated != nil && st.LastTerminationState.Terminated.Reason == "OOMKilled" {
				slog.Warn("OOMKilled", "pod", p.Name) // например, отправить в Slack
			}
		}
	},
})
factory.Start(ctx.Done())
factory.WaitForCacheSync(ctx.Done())
<-ctx.Done()
```

## Операторы

Оператор — контроллер, который приводит реальное состояние кластера к желаемому, описанному вашим собственным ресурсом (CRD). Например, ресурс `InferenceService` с полями `model` и `replicas`, а оператор создаёт Deployment с GPU, Service и HPA.

Стандартный инструментарий — [`kubebuilder`](https://book.kubebuilder.io/) / `controller-runtime`. Ядро оператора — функция **Reconcile**:

```go
func (r *InferenceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var svc aiv1.InferenceService
	if err := r.Get(ctx, req.NamespacedName, &svc); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	deploy := desiredDeployment(&svc) // что должно быть
	if err := ctrl.SetControllerReference(&svc, deploy, r.Scheme); err != nil {
		return ctrl.Result{}, err
	}
	// создать или обновить до желаемого состояния (идемпотентно!)
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error { return nil })
	return ctrl.Result{}, err
}
```

Reconcile должен быть **идемпотентным**: его вызывают многократно и по любому поводу. Так устроены KServe, операторы Postgres (CloudNativePG), ClickHouse и сотни других.

## Проверьте себя

```quiz
? Зачем в client-go информеры вместо периодических запросов `List`?
+ они получают изменения через watch и держат локальный кэш, не нагружая API-сервер
- `List` в client-go не работает
- информеры быстрее пишут в кластер
- они нужны только для CRD

? Что такое оператор Kubernetes?
+ программа, которая следит за ресурсами и приводит кластер к описанному состоянию (цикл согласования)
- администратор кластера
- плагин kubectl
- тип пода

? Как программа внутри пода получает доступ к API Kubernetes?
+ `rest.InClusterConfig()` с токеном сервисного аккаунта, права задаются через RBAC
- через kubeconfig разработчика
- без аутентификации
- через SSH на узел
```
