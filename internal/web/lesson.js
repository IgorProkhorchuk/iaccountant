{
    const exercise = document.querySelector("#posting-exercise");

    exercise.addEventListener("submit", async (event) => {
        event.preventDefault();

        const form = event.target;
        const body = new URLSearchParams(new FormData(form));
        const controls = form.querySelectorAll("fieldset, button[type=submit]");
        const errorMessage = form.querySelector("[data-request-error]");

        controls.forEach((control) => { control.disabled = true; });
        errorMessage.hidden = true;

        try {
            const response = await fetch(form.action, {
                method: "POST",
                headers: { "X-Exercise-Fragment": "1" },
                body,
            });
            if (!response.ok) {
                throw new Error("Could not grade the posting");
            }

            exercise.innerHTML = await response.text();
            exercise.querySelector('[aria-invalid="true"], #posting-feedback')?.focus();
        } catch {
            errorMessage.hidden = false;
            errorMessage.focus();
        } finally {
            controls.forEach((control) => { control.disabled = false; });
        }
    });
}
