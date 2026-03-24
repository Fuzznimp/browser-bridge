const port = browser.runtime.connectNative("browser_bridge");

port.onMessage.addListener(async (msg) => {
  let response;

  switch (msg.name) {
    case "list_tabs": {
      const tabs = await browser.tabs.query({});
      response = tabs.map((t) => `${t.windowId}.${t.id}\t${t.title}\t${t.url}`);
      break;
    }

    case "activate_tab": {
      await browser.tabs.update(msg.tab_id, { active: true });
      await browser.windows.update(
        (await browser.tabs.get(msg.tab_id)).windowId,
        { focused: true },
      );
      response = "OK";
      break;
    }

    case "open_url": {
      await browser.tabs.create({ url: msg.url });
      response = "OK";
      break;
    }

    default:
      response = `unknown command: ${msg.name}`;
  }

  port.postMessage({ response });
});

port.onDisconnect.addListener(() => {
  console.log("browser-bridge: native host disconnected");
});
