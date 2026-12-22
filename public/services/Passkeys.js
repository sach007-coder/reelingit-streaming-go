import API from "./API.js";

// Older browsers have passkeys but not these JSON helpers.
export const passkeysSupported = !!window.PublicKeyCredential?.parseCreationOptionsFromJSON;

const Passkeys = {
    register: async () => {
        const options = await API.beginPasskeyRegistration();
        // Shows the Touch ID prompt. The private key never leaves the device.
        const passkey = await navigator.credentials.create({
            publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(options),
        });
        await API.endPasskeyRegistration(passkey.toJSON());
    },
    authenticate: async () => {
        const options = await API.beginPasskeyLogin();
        const passkey = await navigator.credentials.get({
            publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options),
        });
        return API.endPasskeyLogin(passkey.toJSON());
    },
};

export default Passkeys;
