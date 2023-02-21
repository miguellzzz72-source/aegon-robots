// @ts-nocheck TODO: fix typecheck errors in https://aegn.atlassian.net/browse/RSDK-1897
export const rcLogConditionally = (req: unknown) => {
  if (window.rcDebug) {
    console.log('gRPC call:', req);
  }
};
