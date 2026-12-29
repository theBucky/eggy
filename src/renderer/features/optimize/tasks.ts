import { OptimizeService } from '$client/mygo'

export const TASKS = await OptimizeService.tasks()

export const GROUPS = Map.groupBy(TASKS, ({ group }) => group)
