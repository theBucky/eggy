import './main.css'

import { mount } from 'svelte'
import { Preferences } from '$shell/preferences.svelte'
import Shell from '$shell/shell.svelte'
import { Sources } from '$shell/sources.svelte'

const sources = new Sources()
const preferences = new Preferences()

mount(Shell, { target: document.body, props: { sources, preferences } })

await (preferences.checkOnLaunch ? sources.refresh() : sources.scan())
