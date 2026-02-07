import { useEffect, useState } from 'react';

export function pwaInstall() {
    const [prompt, setPrompt] = useState(null);
    const [installed, setInstalled] = useState(false);

    useEffect(() => {
        const handler = (e) => {
            e.preventDefault();
            setPrompt(e);
        };

        window.addEventListener('beforeinstallprompt', handler);

        if (window.matchMedia('(display-mode: standalone)').matches) {
            setInstalled(true);
        }

        return () => {
            window.removeEventListener('beforeinstallprompt', handler);
        };
    }, []);

    const installPWA = async () => {
        if (!prompt) return;

        prompt.prompt();
        const res = await prompt.userChoice;

        if (res.outcome === 'accepted') {
            setInstalled(true);
        }

        setPrompt(null);
    };

    return {
        canInstallPWA: !!prompt && !installed,
        installPWA
    };
}