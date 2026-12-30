import './main.css'

import { mount } from 'svelte'
import { Preferences } from '$shell/preferences.svelte'
import { reveal } from '$shell/reveal'
import Shell from '$shell/shell.svelte'
import { Sources } from '$shell/sources.svelte'

const sources = new Sources()
const preferences = new Preferences()

mount(Shell, { target: document.body, props: { sources, preferences } })

// Scans compete with WebKit for the first frame.
await reveal()
await (preferences.checkOnLaunch ? sources.refresh() : sources.scan())
