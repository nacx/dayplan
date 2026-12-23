// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package dev.nacx.dayplan.core

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExecutorCoroutineDispatcher
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.job
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.resetMain

/**
 * Ends a test that set Dispatchers.Main to [main]: cancels the view models' scopes and [scopes],
 * waits until every coroutine in them has finished, and only then resets Main and closes [main].
 *
 * Cancelling isn't enough: a cancelled child still running on Default or IO (a flowOn upstream,
 * a call) resumes its parent on Main when it ends, which reads Dispatchers.Main; resetting Main
 * at that moment throws "Dispatchers.Main is used concurrently with setting it". Once a scope's
 * job has completed, nothing in it touches Main again.
 */
@OptIn(ExperimentalCoroutinesApi::class)
fun resetMainAfter(main: ExecutorCoroutineDispatcher, vms: List<ViewModel>, vararg scopes: CoroutineScope) {
    runBlocking {
        (vms.map { it.viewModelScope } + scopes).forEach { it.coroutineContext.job.cancelAndJoin() }
    }
    Dispatchers.resetMain()
    main.close()
}
