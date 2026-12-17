#!/usr/bin/env node
// Offline Chromium fixture. Never connects to an AP, controller or web server.
const assert = require('node:assert/strict');
const path = require('node:path');
const fs = require('node:fs');
const { chromium } = require('playwright');
const views = process.argv[2];
if (!views) throw new Error('Pass the directory containing the UniFi status.js and logs.js');
const read = file => fs.readFileSync(path.join(views, file), 'utf8');

(async () => {
  const browser = await chromium.launch({executablePath: process.env.CHROME || undefined,
    args: ['--disable-background-networking']});
  try {
    const ctx = await browser.newContext({offline:true, serviceWorkers:'block'});
    const errors = [];
    await ctx.route('**/*', route => route.abort());
    const page = await ctx.newPage();
    page.on('pageerror', e => errors.push(e.message));
    const counts = await page.evaluate(async ([status, logs]) => {
      String.prototype.format = function(x){ return this.replace('%s', String(x)); };
      let tick, calls = 0, logText = 'fixture', data = {running:true, updated:'2025-01-01T00:00:00Z'};
      const E = (tag, props, children) => {
        const node = document.createElement(tag);
        for (const [k,v] of Object.entries(props)) {
          if (typeof v === 'function') node.addEventListener(k,v);
          else node.setAttribute(k,v);
        }
        if (children != null) node.append(...[children].flat());
        return node;
      };
      const make = code => new Function('view','rpc','E','_','poll','dom','uci', code)(
        {extend:x=>x}, {declare:()=>async()=>{ calls++;return {status:JSON.stringify(data), text:logText}; }},
        E, x=>x, {add:fn=>{tick=fn;}}, {content:(el,v)=>el.replaceChildren(v)}, {get:()=>10});
      const panel = make(status).render(data);
      document.body.replaceChildren(panel);
      const table = panel.querySelector('table'), first = table.rows[0], adopted = table.rows[1];
      Object.defineProperty(document,'hidden',{value:true, configurable:true});
      await tick();
      const hidden=calls;
      Object.defineProperty(document,'hidden',{value:false});
      await Promise.all([tick(),tick()]);
      const dedup=calls;
      if (adopted !== table.rows[1]) throw Error('unchanged status rewritten');
      data.adopted = true;
      await tick();
      if (first !== table.rows[0] || table.rows[1]===adopted || !panel.contains(table)) throw Error('row update');
      panel.remove();
      await tick();
      const detached=calls;
      const log = make(logs).render('fixture');
      document.body.replaceChildren(log);
      await tick();
      const off=calls, pre=log.querySelector('pre').firstChild;
      log.querySelector('[type=checkbox]').checked=true;
      await tick();
      if (pre !== log.querySelector('pre').firstChild) throw Error('unchanged log rewritten');
      Object.defineProperty(document,'hidden',{value:true});
      await tick();
      if (calls !== 3) throw Error('hidden log poll');
      Object.defineProperty(document,'hidden',{value:false});
      logText='fixture\nupdated';
      const search=log.querySelector('[type=search]');
      search.value='updated';
      search.dispatchEvent(new Event('input'));
      await Promise.all([tick(),tick()]);
      if (log.querySelector('pre').textContent !== 'updated') throw Error('filter lost after refresh');
      log.remove();
      await tick();
      return [hidden,dedup,detached,off,calls];
    }, [read('status.js'),read('logs.js')]);
    assert.deepEqual(counts,[0,1,2,2,4]);
    assert.deepEqual(errors,[]);
    console.log('PASS UniFi views, hidden/detached skip, coalesced reads, single row change, opt-in filtered logs');
  } finally { await browser.close(); }
})().catch(e=>{console.error(e);process.exitCode=1;});
