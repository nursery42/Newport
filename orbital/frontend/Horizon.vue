<template>
  <svg class="orb-sky" viewBox="0 0 1200 420" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
    <defs>
      <radialGradient id="haze" cx="76%" cy="70%" r="65%">
        <stop stop-color="#9185ef"/><stop offset=".36" stop-color="#2f50b8"/><stop offset=".68" stop-color="#172656"/><stop offset="1" stop-color="#080e26"/>
      </radialGradient>
      <radialGradient id="planet" cx="50%" cy="50%" r="50%">
        <stop offset=".74" stop-color="#080f29"/><stop offset=".87" stop-color="#112555"/>
        <stop offset=".95" stop-color="#2354af"/><stop offset=".99" stop-color="#739eee"/><stop offset="1" stop-color="#ebfbff"/>
      </radialGradient>
      <radialGradient id="flare">
        <stop stop-color="white"/><stop offset=".12" stop-color="#e2f9ff"/><stop offset=".36" stop-color="#86d7ff" stop-opacity=".58"/><stop offset="1" stop-color="#a2d1ff" stop-opacity="0"/>
      </radialGradient>
      <pattern id="points" width="7" height="7" patternUnits="userSpaceOnUse"><circle cx="3" cy="3" r=".85" fill="#b9d6ff" /></pattern>
      <linearGradient id="shade"><stop stop-color="#080e26"/><stop offset=".52" stop-color="#080e26" stop-opacity="0"/></linearGradient>
      <filter id="mist" x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="9"/></filter>
    </defs>
    <path fill="url(#haze)" d="M0 0H1200V420H0z"/>
    <circle v-for="n in 205" :key="n" :cx="(n*887)%1201" :cy="(n*n*19)%421" :r="n%11 ? .7 : 1.35" :opacity=".22+n%7*.1" fill="white"/>
    <g transform="rotate(-17 1020 850)">
      <circle cx="1020" cy="850" r="688" stroke="#8ccaff" stroke-width="18" filter="url(#mist)" fill="none"/>
      <circle cx="1020" cy="850" r="688" fill="url(#planet)"/>
      <circle cx="1020" cy="850" r="685" fill="url(#points)" opacity=".36"/>
      <g fill="none" stroke="#b8daff" opacity=".33" stroke-width=".8">
        <ellipse v-for="n in 10" :key="n" cx="1020" cy="850" :rx="66*n" ry="688" />
        <ellipse v-for="n in 7" :key="n" cx="1020" cy="850" rx="688" :ry="688-n*n*6.2" />
      </g>
    </g>
    <g transform="rotate(-22 930 230)" fill="none" stroke="#dae9ff">
      <ellipse cx="930" cy="230" rx="450" ry="91" opacity=".68"/>
      <ellipse cx="930" cy="230" rx="499" ry="111" opacity=".44" stroke-dasharray="2 6"/>
      <circle cx="615" cy="295" r="4" fill="white"/>
      <circle cx="615" cy="295" r="26" fill="url(#flare)" stroke="none"/>
    </g>
    <ellipse cx="870" cy="178.5" rx="133" ry="55" fill="url(#flare)"/>
    <ellipse cx="870" cy="178.5" rx="181" ry="3" fill="url(#flare)"/>
    <path fill="url(#shade)" d="M0 0H1200V420H0z"/>
  </svg>
</template>
