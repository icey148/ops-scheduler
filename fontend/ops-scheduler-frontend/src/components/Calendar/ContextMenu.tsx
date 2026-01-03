type MenuItem = {
    label: string
    onClick: () => void
}

let menu: HTMLDivElement | null = null

export function showContextMenu(x: number, y: number, items: MenuItem[]) {
    hideContextMenu()

    menu = document.createElement("div")
    menu.style.position = "fixed"
    menu.style.left = `${x}px`
    menu.style.top = `${y}px`
    menu.style.background = "#fff"
    menu.style.border = "1px solid #ddd"
    menu.style.zIndex = "9999"

    items.forEach(item => {
        const el = document.createElement("div")
        el.innerText = item.label
        el.style.padding = "8px 12px"
        el.style.cursor = "pointer"
        el.onclick = () => {
            item.onClick()
            hideContextMenu()
        }
        menu!.appendChild(el)
    })

    document.body.appendChild(menu)
    document.addEventListener("click", hideContextMenu, { once: true })
}

function hideContextMenu() {
    if (menu) {
        document.body.removeChild(menu)
        menu = null
    }
}
