// rea decompile_all
// name: main.(*Router).end
// address: 0x6da580
// body: available
// range: 0x6da580-0x6da66c inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__end(main_Router *r,int lane,bool receive)

{
  sync_Mutex *psVar1;
  main_Router *extraout_RAX;
  char extraout_CL;
  internal_sync_Mutex *m;
  sdword sVar2;
  uint extraout_RBX;
  undefined1 *puVar3;
  undefined1 *unaff_RBP;
  undefined1 *puVar4;
  int unaff_R14;
  bool bVar5;
  
  do {
    puVar3 = (undefined1 *)register0x00000020;
    puVar4 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar4 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(main_Router **)((int)register0x00000020 + 8) = r;
      m = &(r->mu).mu;
      LOCK();
      bVar5 = (r->mu).mu.state == 0;
      if (bVar5) {
        (r->mu).mu.state = 1;
      }
      UNLOCK();
      if (!bVar5) {
        *(int *)((int)register0x00000020 + 0x10) = lane;
        *(bool *)((int)register0x00000020 + 0x18) = receive;
        *(internal_sync_Mutex **)((int)register0x00000020 + -0x10) = m;
        *(undefined8 *)((int)register0x00000020 + -0x28) = 0x6da5c9;
        internal_sync___Mutex__lockSlow(m);
        receive = *(bool *)((int)register0x00000020 + 0x18);
                    /* Unresolved local var: int32 new@[???] */
        m = *(internal_sync_Mutex **)((int)register0x00000020 + -0x10);
        lane = *(uint *)((int)register0x00000020 + 0x10);
        r = *(main_Router **)((int)register0x00000020 + 8);
      }
      if (receive == false) {
        if ((uint)lane < 3) {
          r->sending[lane] = false;
          goto code_r0x006da604;
        }
        *(undefined8 *)((int)register0x00000020 + -0x28) = 0x6da63d;
        runtime_panicBounds();
      }
      else if ((uint)lane < 3) {
        r->receiving[lane] = false;
code_r0x006da604:
        LOCK();
        psVar1 = &r->mu;
        sVar2 = (psVar1->mu).state;
        (psVar1->mu).state = (psVar1->mu).state + -1;
        UNLOCK();
        sVar2 = sVar2 + -1;
        if (sVar2 != 0) {
          *(undefined8 *)((int)register0x00000020 + -0x28) = 0x6da61a;
          internal_sync___Mutex__unlockSlow(m,sVar2);
          r = *(main_Router **)((int)register0x00000020 + 8);
        }
        *(undefined8 *)((int)register0x00000020 + -0x28) = 0x6da632;
        sync___WaitGroup__Add(&r->wg,-1);
        return;
      }
      puVar3 = (undefined1 *)((int)register0x00000020 + -0x20);
      *(undefined8 *)((int)register0x00000020 + -0x28) = 0x6da645;
      runtime_panicBounds();
      r = extraout_RAX;
      lane = extraout_RBX;
      receive = (bool)extraout_CL;
    }
    *(main_Router **)(puVar3 + 8) = r;
    *(int *)(puVar3 + 0x10) = lane;
    puVar3[0x18] = receive;
    *(undefined8 *)(puVar3 + -8) = 0x6da659;
    runtime_morestack_noctxt();
    r = *(main_Router **)(puVar3 + 8);
    lane = *(int *)(puVar3 + 0x10);
    receive = (bool)puVar3[0x18];
    register0x00000020 = (BADSPACEBASE *)puVar3;
    unaff_RBP = puVar4;
  } while( true );
}

