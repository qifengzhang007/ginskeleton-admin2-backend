package set_timer

import (
	"ginskeleton/app/global/variable"
	"ginskeleton/app/model/wf"
	"sync/atomic"
	"time"
)

func SetWfTimer() {
	checkSecond := variable.ConfigYml.GetInt("WfSet.TimerApproveNodeCheckSeccond")
	if checkSecond <= 0 {
		return
	}

	var isRunning int32
	ticker := time.NewTicker(time.Duration(checkSecond) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// 上次任务尚未执行完毕时，跳过本次检查，避免重复执行
		if !atomic.CompareAndSwapInt32(&isRunning, 0, 1) {
			continue
		}
		go func() {
			defer atomic.StoreInt32(&isRunning, 0)
			wf.CreateWfApproveActionFactory("").HanderTimerNodeForWfNext()
		}()
	}
}
