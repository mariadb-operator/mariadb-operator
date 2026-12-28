package conditions

import (
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func SetBinlogReplayFenced(c Conditioner) {
	c.SetCondition(metav1.Condition{
		Type:    mariadbv1alpha1.ConditionTypeBinlogReplayFenced,
		Status:  metav1.ConditionTrue,
		Reason:  mariadbv1alpha1.ConditionReasonPendingBinlogReplay,
		Message: "Services stopped while binlog replay is pending",
	})
}

func SetBinlogReplayUnfenced(c Conditioner) {
	c.SetCondition(metav1.Condition{
		Type:    mariadbv1alpha1.ConditionTypeBinlogReplayFenced,
		Status:  metav1.ConditionFalse,
		Reason:  mariadbv1alpha1.ConditionReasonReplayBinlogs,
		Message: "Services started after binlog replay",
	})
}
