package Control {
 part def Panel {
    port power;
    exhibit state mode {
       entry; then idle;
       state idle;
       transition activate first idle then running;
       state running;
    }
 }
}
