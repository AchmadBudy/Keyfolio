export interface Key {
    id: number;
    name: string;
    fingerprint: string;
    publicKey: string;
    createdAt: string;
}
export type Mode = 'new' | 'rename' | 'delete' | 'download';
