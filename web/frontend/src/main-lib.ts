import './index.css';
import type { Credentials } from '@aegonrobotics/rpc';
import RemoteControlCards from './components/remote-control-cards.svelte';

export const createRcApp = (target: HTMLElement, props: {
  host: string;
  bakedAuth?: { authEntity: string; creds: Credentials; };
  supportedAuthTypes?: string[];
  webrtcEnabled: boolean;
  signalingAddress: string
}) => new RemoteControlCards({ target, props });
