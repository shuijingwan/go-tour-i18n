(() => {
  const nav=document.querySelector('[data-project-nav]');
  if(!nav)throw new Error('shared project navigation missing');
  const desktop=nav.parentElement, details=nav.querySelector('details'), summary=details.querySelector('summary');
  const media=matchMedia('(max-width:57.699rem)');
  // Only the Site host has a navigation drawer. Tour retains its compact
  // native header and course navigation; the language details stays there.
  const drawer=document.querySelector('.NavigationDrawer.js-header'), toggle=document.querySelector('.js-headerMenuButton');
  const drawerOpen=()=>media.matches&&!!drawer&&drawer.classList.contains('is-active');
  const move=()=>{details.open=false;if(drawer)(media.matches?drawer.querySelector('.NavigationDrawer-nav'):desktop).append(nav)};
  move();media.addEventListener('change',move);
  if(drawer)new MutationObserver(()=>{const open=drawer.classList.contains('is-active');toggle.setAttribute('aria-expanded',String(open));if(!open)details.open=false}).observe(drawer,{attributes:true,attributeFilter:['class']});
  // Consume both phases of an owned Escape. The Site drawer also handles
  // bubbling keyup; letting that phase through would dismiss both layers.
  let escapeKeyUpPending=false;
  document.addEventListener('keydown',e=>{
    if(e.key==='Escape'){
      if(escapeKeyUpPending&&e.repeat){e.preventDefault();e.stopPropagation();return}
      if(details.open){details.open=false;summary.focus()}
      else if(drawerOpen()){toggle.click();toggle.focus()}
      else return;
      escapeKeyUpPending=true;
      e.preventDefault();e.stopPropagation();
    }
    if(e.key==='Tab'&&drawerOpen()){
      const controls=[...drawer.querySelectorAll('a[href],button,summary')].filter(n=>n.getBoundingClientRect().width>0&&n.getBoundingClientRect().height>0);
      const i=controls.indexOf(document.activeElement),next=i+(e.shiftKey?-1:1);
      if(i>=0){e.preventDefault();e.stopImmediatePropagation();if(next<0||next>=controls.length){toggle.click();toggle.focus()}else controls[next].focus()}
    }
  },true);
  document.addEventListener('keyup',e=>{
    if(e.key==='Escape'&&escapeKeyUpPending){
      escapeKeyUpPending=false;
      e.preventDefault();e.stopPropagation();
    }
  },true);
  document.addEventListener('click',e=>{if(details.open&&!details.contains(e.target))details.open=false});

  // Apply the existing double-dash presentation to natural-language body
  // text, including content inserted by the course router. Keep the original
  // text, whitespace, links and protected markup intact.
  const prose='main,.slide-content,.list-wrapper';
  const protectedContent='pre,code,kbd,samp,var,script,style,textarea,input,button,select,option,svg,math,template,noscript,[hidden],[aria-hidden="true"],[contenteditable],[translate="no"],.notranslate,.CodeMirror,.output,.ProseDashSeparator';
  function spaceDash(text){
    const parent=text.parentElement;
    if(!parent||!parent.closest(prose)||parent.closest(protectedContent)||!text.data.includes('——'))return;
    const parts=text.data.split(/(—+)/);
    if(!parts.includes('——'))return;
    const fragment=document.createDocumentFragment();
    for(const part of parts){
      if(part==='——'){
        const span=document.createElement('span');
        span.className='ProseDashSeparator';
        span.textContent=part;
        fragment.append(span);
      }else if(part)fragment.append(part);
    }
    text.replaceWith(fragment);
  }
  function spaceProse(node){
    if(node.nodeType===Node.TEXT_NODE){spaceDash(node);return}
    if(node.nodeType!==Node.ELEMENT_NODE||node.closest(protectedContent))return;
    const roots=node.closest(prose)?[node]:node.querySelectorAll(prose);
    for(const root of roots){
      const walker=document.createTreeWalker(root,NodeFilter.SHOW_TEXT);
      const texts=[];
      for(let text=walker.nextNode();text;text=walker.nextNode())texts.push(text);
      texts.forEach(spaceDash);
    }
  }
  // Observe actual body hosts and the course outlet, allowing subsequent
  // in-place navigation without observing the whole document or editor.
  const bodyHosts=prose+',[ng-view]';
  const observer=new MutationObserver(records=>{
    for(const record of records){
      if(record.type==='characterData')spaceDash(record.target);
      else record.addedNodes.forEach(spaceProse);
    }
  });
  for(const host of document.querySelectorAll(bodyHosts)){
    if(host.parentElement.closest(bodyHosts))continue;
    spaceProse(host);
    observer.observe(host,{childList:true,characterData:true,subtree:true});
  }
})();
