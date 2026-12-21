<template>
  <svg class="orbit-print" viewBox="0 0 640 486" fill="none" aria-hidden="true">
    <defs>
      <radialGradient :id="id+'light'" cx=".27" cy=".16" r=".87">
        <stop stop-color="#ebf3ff"/>
        <stop offset=".22" stop-color="#95b9ff"/>
        <stop offset=".48" stop-color="#416dfb"/>
        <stop offset=".74" stop-color="#1537ce"/>
        <stop offset="1" stop-color="#081757"/>
      </radialGradient>
      <filter :id="id+'grain'" x="0%" y="0%" width="100%" height="100%">
        <feTurbulence type="fractalNoise" baseFrequency=".68" numOctaves="3" stitchTiles="stitch" seed="17"/>
        <feColorMatrix type="saturate" values="0"/>
        <feComponentTransfer>
          <feFuncR type="linear" slope="3" intercept="-1"/>
          <feFuncG type="linear" slope="3" intercept="-1"/>
          <feFuncB type="linear" slope="3" intercept="-1"/>
        </feComponentTransfer>
      </filter>
      <clipPath :id="id+'disc'"><circle cx="325" cy="244" r="162"/></clipPath>
      <pattern :id="id+'dots'" width="3.5" height="3.5" patternUnits="userSpaceOnUse" patternTransform="rotate(28)">
        <circle cx="1" cy="1" r=".7" fill="#0a2073"/>
      </pattern>
      <path :id="id+'star'" d="M0-17Q1-1 14 0Q1 1 0 17Q-1 1-14 0Q-1-1 0-17" fill="currentColor"/>
    </defs>
    <g stroke="currentColor">
      <circle cx="325" cy="244" r="208" stroke-dasharray="2 6" opacity=".42"/>
      <path d="M325 22v444M60 244h530" opacity=".15" stroke-dasharray="5 5"/>
      <path d="M319 36h12m-6-6v12m-6 410h12m-6-6v12M110 244h14m-7-7v14m408-7h14m-7-7v14" opacity=".7"/>
      <g transform="rotate(-25 325 244)">
        <ellipse cx="325" cy="244" rx="304" ry="72" stroke-width="1.5"/>
        <ellipse cx="325" cy="244" rx="279" ry="59" opacity=".55"/>
        <ellipse cx="325" cy="244" rx="252" ry="48" stroke-dasharray="3 5" opacity=".55"/>
      </g>
    </g>
    <g :clip-path="'url(#'+id+'disc)'" style="isolation:isolate">
      <circle cx="325" cy="244" r="162" :fill="'url(#'+id+'light)'"/>
      <circle cx="325" cy="244" r="162" :fill="'url(#'+id+'dots)'" opacity=".32"/>
      <path d="M162 81h326v326H162z" :filter="'url(#'+id+'grain)'" opacity=".66" style="mix-blend-mode:overlay"/>
      <g transform="rotate(-25 325 244)" stroke="#fff">
        <path d="M21 244a304 72 0 0 0 608 0" stroke-width="2.4"/>
        <path d="M46 244a279 59 0 0 0 558 0" opacity=".76"/>
        <path d="M73 244a252 48 0 0 0 504 0" stroke-dasharray="3 5" opacity=".65"/>
      </g>
    </g>
    <g fill="currentColor">
      <circle cx="116" cy="95" r="2.6"/><circle cx="82" cy="272" r="2"/>
      <circle cx="486" cy="65" r="2.8"/><circle cx="582" cy="298" r="2"/>
      <circle cx="454" cy="427" r="2"/><circle cx="154" cy="409" r="2.5"/>
    </g>
    <use :href="'#'+id+'star'" transform="translate(149 145) scale(1.4)"/>
    <use :href="'#'+id+'star'" transform="translate(208 57) scale(.55)"/>
    <use :href="'#'+id+'star'" transform="translate(527 343) scale(.8)"/>
    <circle cx="555" cy="96" r="16" fill="#ff572d"/>
    <circle cx="555" cy="96" r="23" stroke="#ff572d" stroke-dasharray="2 4"/>
    <circle cx="127" cy="386" r="7" fill="currentColor"/>
  </svg>
</template>
<script setup lang="ts">
import { useId } from 'vue'
const id = useId()
</script>
