export default defineEventHandler((event) => {
  const config = useRuntimeConfig();
  const url = getRequestURL(event);

  const target = new URL(url.pathname + url.search, config.apiBase);

  return proxyRequest(event, target.toString());
});
