package main

import (
	"flag"
	"os"

	appruntimecoreapplication "github.com/sap/app-operator-runtime/pkg/core/application"
	appruntimecoreapplicationversion "github.com/sap/app-operator-runtime/pkg/core/applicationversion"
	appruntimecoretenant "github.com/sap/app-operator-runtime/pkg/core/tenant"
	appruntimecoretenantoperation "github.com/sap/app-operator-runtime/pkg/core/tenantoperation"

	"k8s.io/apimachinery/pkg/runtime"
	ctrlutilruntime "k8s.io/apimachinery/pkg/util/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlhealthz "sigs.k8s.io/controller-runtime/pkg/healthz"
	ctrlzap "sigs.k8s.io/controller-runtime/pkg/log/zap"
	ctrlmetricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/cbarbian-sap/foo-operator/apis/example.com/v1alpha1"
	"github.com/cbarbian-sap/foo-operator/internal/generator"
)

func main() {
	var metricsAddr string
	var probeAddr string
	var enableLeaderElection bool
	var leaderElectionId string

	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080",
		"The address the metric endpoint binds to.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081",
		"The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. Enabling this will ensure there is only one active controller manager.")
	flag.StringVar(&leaderElectionId, "leader-election-id", "foo-operator.example.com",
		"The ID for leader election.")
	opts := ctrlzap.Options{
		Development: false,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	scheme := runtime.NewScheme()
	ctrlutilruntime.Must(v1alpha1.AddToScheme(scheme))
	setupLog := ctrl.Log.WithName("setup")
	ctrl.SetLogger(ctrlzap.New(ctrlzap.UseFlagOptions(&opts)))

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Client: ctrlclient.Options{
			Cache: &ctrlclient.CacheOptions{
				DisableFor: []ctrlclient.Object{},
			},
		},
		LeaderElection:                enableLeaderElection,
		LeaderElectionID:              leaderElectionId,
		LeaderElectionReleaseOnCancel: true,
		Metrics: ctrlmetricsserver.Options{
			BindAddress: metricsAddr,
		},
		HealthProbeBindAddress: probeAddr,
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	if err := appruntimecoreapplication.NewReconciler[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant]("fooapplication", mgr.GetConfig(), v1alpha1.SchemeBuilder, generator.NewApplicationGenerator()).
		SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Application")
		os.Exit(1)
	}

	if err := appruntimecoreapplicationversion.NewReconciler[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant]("fooapplicationversion", mgr.GetConfig(), v1alpha1.SchemeBuilder, generator.NewApplicationVersionGenerator()).
		SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "ApplicationVersion")
		os.Exit(1)
	}

	if err := appruntimecoretenant.NewReconciler[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant, *v1alpha1.TenantOperation]("footenant", mgr.GetConfig(), v1alpha1.SchemeBuilder, generator.NewTenantGenerator()).
		SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "Tenant")
		os.Exit(1)
	}

	if err := appruntimecoretenantoperation.NewReconciler[*v1alpha1.Application, *v1alpha1.ApplicationVersion, *v1alpha1.Tenant, *v1alpha1.TenantOperation]("footenantoperation", mgr.GetConfig(), v1alpha1.SchemeBuilder, generator.NewTenantOperationGenerator()).
		SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "TenantOperation")
		os.Exit(1)
	}

	if err := mgr.AddHealthzCheck("healthz", ctrlhealthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", ctrlhealthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}
