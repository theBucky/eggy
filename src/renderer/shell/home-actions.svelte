<script lang="ts">
  import { Button } from '$primitives/ui/button'
  import type { Sources } from './sources.svelte'

  let { sources }: { sources: Sources } = $props()

  let upgradeWidth = $state<number>()
</script>

<div class="actions" data-fused={sources.checking || undefined}>
  <div class="fluid" aria-hidden="true">
    <div class="waist"></div>
    <div class="half left"></div>
    <div class="half right"></div>
  </div>
  <span class="caption" aria-hidden="true">Checking</span>
  <span class="sr-only" role="status">{sources.checking ? 'Checking' : ''}</span>
  <Button
    variant="secondary"
    class="col-start-1 row-start-1 bg-transparent hover:bg-transparent disabled:opacity-100"
    disabled={sources.busy}
    onclick={() => sources.refresh()}
  >
    <span class="label left">Check</span>
  </Button>
  <Button
    variant="primary"
    class="col-start-2 row-start-1 bg-transparent hover:bg-transparent disabled:opacity-100"
    disabled={sources.bulk !== 'ready'}
    onclick={() => sources.upgradeOutdated()}
  >
    <span
      class="label right"
      style:width={upgradeWidth === undefined ? undefined : `${upgradeWidth}px`}
    >
      <span bind:offsetWidth={upgradeWidth}>
        {sources.bulk === 'running' ? 'Upgrading' : 'Upgrade everything'}
      </span>
    </span>
  </Button>
</div>

<style>
  @property --fluid-spread {
    syntax: '<number>';
    inherits: true;
    initial-value: 0;
  }

  @property --fluid-relax {
    syntax: '<number>';
    inherits: true;
    initial-value: 0;
  }

  @property --fluid-snap {
    syntax: '<number>';
    inherits: true;
    initial-value: 0;
  }

  @property --fluid-ink {
    syntax: '<number>';
    inherits: true;
    initial-value: 0;
  }

  @property --fluid-ring {
    syntax: '<number>';
    inherits: true;
    initial-value: 0;
  }

  @property --fluid-rest {
    syntax: '<number>';
    inherits: true;
    initial-value: 0;
  }

  /* Registered to resolve once per restyle. Unregistered, each formula expands into every value built
     on it, and restyling takes four times as long. */
  @property --fluid-waist {
    syntax: '<length>';
    inherits: true;
    initial-value: 0px;
  }

  @property --fluid-fillet {
    syntax: '<length>';
    inherits: true;
    initial-value: 0px;
  }

  @property --fluid-rise {
    syntax: '<length>';
    inherits: true;
    initial-value: 0px;
  }

  @property --fluid-left-fill {
    syntax: '<color>';
    inherits: true;
    initial-value: transparent;
  }

  @property --fluid-right-fill {
    syntax: '<color>';
    inherits: true;
    initial-value: transparent;
  }

  .actions {
    --part: linear(
      0,
      0.015 1.3%,
      0.062 2.7%,
      0.145 4.3%,
      0.29 6.4%,
      0.788 12.6%,
      0.96 15.1%,
      1.08 17.3%,
      1.166 19.4%,
      1.223 21.6%,
      1.251 23.9%,
      1.249 26.5%,
      1.209 29.8%,
      1.013 39.9%,
      0.959 44.3%,
      0.936 48.8%,
      0.946 54.6%,
      1.008 68.2%,
      1.016 77.4%,
      1
    );
    --settle: linear(
      0,
      0.015 1.8%,
      0.065 3.9%,
      0.158 6.4%,
      0.329 10%,
      0.673 16.8%,
      0.835 20.6%,
      0.953 24.1%,
      1.037 27.6%,
      1.093 31.2%,
      1.122 35.3%,
      1.123 40.3%,
      1.076 49.2%,
      1.011 60.5%,
      0.986 70.8%,
      0.992 89.4%,
      1
    );
    --join: linear(
      0,
      0.016 2%,
      0.063 4.2%,
      0.16 7.1%,
      0.367 11.9%,
      0.646 18.2%,
      0.806 22.5%,
      0.922 26.5%,
      1.007 30.6%,
      1.063 35%,
      1.091 39.9%,
      1.091 46.3%,
      1.007 69.4%,
      0.991 84.2%,
      1
    );
    --wobble: linear(
      1,
      1 24.3%,
      1.035 26.1%,
      1.059 27.9%,
      1.072 29.6%,
      1.075 31.5%,
      1.064 33.8%,
      1.035 37%,
      0.993 41.1%,
      0.974 44.1%,
      0.968 46.8%,
      0.973 50.2%,
      1.008 58.7%,
      1.014 63.2%,
      1.005 70.1%,
      0.994 77.4%,
      1.003 96.3%,
      1
    );
    --tall: calc(var(--spacing) * 7);
    --apart: calc(var(--spacing) * 2);
    --gap: calc(var(--apart) * max(0, var(--fluid-spread)));
    --end: calc(var(--tall) / 2 - (var(--tall) / 2 - var(--radius-lg)) * var(--fluid-relax));
    --flat: calc(var(--tall) / 2 - var(--end));
    --thread: calc(var(--tall) / (1 + pow(var(--gap) / 1.8px, 1.6)));
    --fluid-waist: calc(var(--thread) - var(--fluid-snap) * (var(--thread) + var(--gap)));
    --reach: calc(var(--fluid-waist) / 2 - var(--flat));
    --corner-fillet: calc(
      (var(--gap) * var(--gap) / 4 + var(--gap) * var(--end) + var(--reach) * var(--reach)) /
        max(var(--tall) - var(--fluid-waist), 0.01px)
    );
    --on-corner: max(0, sign(var(--corner-fillet) + var(--reach)));
    --fluid-fillet: calc(
      var(--gap) / 2 + (var(--corner-fillet) - var(--gap) / 2) * var(--on-corner)
    );
    --fluid-rise: calc(var(--fluid-fillet) + var(--fluid-waist) / 2);
    --shoulder: calc(
      var(--fluid-rise) + var(--on-corner) *
        (
          var(--flat) + var(--end) * (var(--fluid-rise) - var(--flat)) /
            (var(--end) + var(--fluid-fillet)) - var(--fluid-rise)
        )
    );
    --fused-fill: color-mix(in srgb, var(--primary) 50%, transparent);
    --left-ink: color-mix(
      in srgb,
      var(--fluid-left-fill) calc(var(--fluid-ink) * 100%),
      var(--fused-fill)
    );
    --right-ink: color-mix(
      in srgb,
      var(--fluid-right-fill) calc(var(--fluid-ink) * 100%),
      var(--fused-fill)
    );
    --fluid-spread: 1;
    --fluid-relax: 1;
    --fluid-snap: 1;
    --fluid-ink: 1;
    --fluid-left-fill: var(--secondary);
    --fluid-right-fill: var(--primary);
    display: grid;
    grid-template-columns: auto auto;
    column-gap: var(--apart);
    isolation: isolate;
  }

  .actions[data-fused] {
    --fluid-spread: 0;
    --fluid-relax: 0;
    --fluid-snap: 0;
    --fluid-ink: 0;
    --fluid-ring: 1;
    --fluid-rest: 1;
  }

  .actions:has(:global(button:enabled:hover > .left)) {
    --fluid-left-fill: var(--secondary-hover);
  }

  .actions:has(:global(button:disabled > .left)) {
    --fluid-left-fill: color-mix(in srgb, var(--secondary) 50%, transparent);
  }

  .actions:has(:global(button:enabled:hover > .right)) {
    --fluid-right-fill: color-mix(in oklab, var(--primary) 90%, transparent);
  }

  .actions:has(:global(button:disabled > .right)) {
    --fluid-right-fill: var(--fused-fill);
  }

  .fluid {
    display: grid;
    grid-area: 1 / 1 / 2 / -1;
    grid-template-columns: subgrid;
    z-index: -1;
    scale: 1 calc(1 + var(--fluid-ring) - var(--fluid-rest));
    pointer-events: none;
  }

  /* Resizing a layer that is already painted keeps every edge equally soft. Painting at each new
     size leaves the edge fainter where the waist shows alone than where a half covers it. */
  .actions[data-fused] .fluid {
    will-change: scale;
  }

  .fluid > * {
    grid-row: 1;
  }

  .half {
    --inner-shape: superellipse(calc(1 + 0.25 * var(--fluid-relax)));
    height: var(--tall);
  }

  .half.left {
    grid-column: 1;
    margin-right: calc((var(--gap) - var(--apart)) / 2);
    border-radius: var(--radius-lg) var(--end) var(--end) var(--radius-lg);
    corner-right-shape: var(--inner-shape);
    background: linear-gradient(var(--left-ink) 0 0), var(--background);
  }

  .half.right {
    grid-column: 2;
    margin-left: calc((var(--gap) - var(--apart)) / 2);
    border-radius: var(--end) var(--radius-lg) var(--radius-lg) var(--end);
    corner-left-shape: var(--inner-shape);
    background: linear-gradient(var(--right-ink) 0 0), var(--background);
  }

  .actions:has(:global(button:enabled:active > .left)) .half.left,
  .actions:has(:global(button:enabled:active > .right)) .half.right {
    translate: 0 1px;
  }

  .waist {
    /* A closed waist would otherwise lose half a pixel of its top and bottom edge to the fade. */
    --soften: max(0px, 0.5px - var(--gap) / 2);
    --cut:
      transparent calc(var(--fluid-fillet) - 0.5px - var(--soften)),
      #000 calc(var(--fluid-fillet) + 0.5px - var(--soften));
    grid-column: 1;
    place-self: center end;
    /* A mask lifts an element above its unmasked siblings, and the waist belongs under the
       halves. */
    z-index: -1;
    width: calc(var(--gap) + var(--tall));
    height: calc(var(--shoulder) * 2);
    margin-right: calc((var(--apart) + var(--gap) + var(--tall)) / -2);
    background: linear-gradient(
      to right,
      var(--left-ink) calc(var(--tall) / 2 - 1px),
      var(--right-ink) calc(var(--tall) / 2 + 0.6 * var(--gap))
    );
    mask-image:
      radial-gradient(circle at 50% calc(50% - var(--fluid-rise)), var(--cut)),
      radial-gradient(circle at 50% calc(50% + var(--fluid-rise)), var(--cut));
    mask-composite: intersect;
  }

  .caption {
    grid-area: 1 / 1 / 2 / -1;
    place-self: center;
    color: color-mix(in srgb, var(--primary-foreground) 50%, var(--background));
    opacity: 0;
    filter: blur(2px);
    pointer-events: none;
  }

  .actions[data-fused] .caption {
    opacity: 1;
    filter: none;
  }

  .label {
    display: inline-flex;
    justify-content: center;
  }

  .actions :global(button:disabled > .label) {
    color: color-mix(in srgb, currentColor 50%, var(--background));
  }

  .actions[data-fused] .label {
    opacity: 0;
    filter: blur(2px);
  }

  .actions[data-fused] .label.left {
    translate: 8px;
  }

  .actions[data-fused] .label.right {
    translate: -8px;
  }

  @media (prefers-reduced-motion: no-preference) {
    .actions {
      transition:
        --fluid-spread 640ms var(--part),
        --fluid-snap 110ms cubic-bezier(0.2, 0.9, 0.3, 1) 180ms,
        --fluid-relax 450ms var(--settle) 180ms,
        --fluid-ink 240ms ease-out 50ms,
        --fluid-ring 120ms ease-out,
        --fluid-rest 120ms ease-out,
        --fluid-left-fill 150ms,
        --fluid-right-fill 150ms;
    }

    .actions[data-fused] {
      transition:
        --fluid-snap 70ms ease-out,
        --fluid-relax 120ms ease-out,
        --fluid-spread 350ms var(--join) 30ms,
        --fluid-ink 100ms ease-out,
        --fluid-ring 560ms var(--wobble),
        --fluid-left-fill 150ms,
        --fluid-right-fill 150ms;
    }

    .half {
      transition: translate 150ms cubic-bezier(0.4, 0, 0.2, 1);
    }

    .caption {
      transition: 80ms ease-out;
      transition-property: opacity, filter;
    }

    .actions[data-fused] .caption {
      transition-duration: 150ms;
      transition-delay: 100ms;
    }

    .label {
      transition:
        width 200ms ease-out,
        color 150ms cubic-bezier(0.4, 0, 0.2, 1),
        opacity 200ms ease-out 60ms,
        filter 200ms ease-out 60ms,
        translate 450ms var(--settle) 50ms;
    }

    .actions[data-fused] .label {
      transition:
        width 200ms ease-out,
        color 150ms cubic-bezier(0.4, 0, 0.2, 1),
        opacity 100ms ease-out,
        filter 100ms ease-out,
        translate 100ms ease-out;
    }
  }
</style>
