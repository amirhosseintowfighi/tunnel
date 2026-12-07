// rea decompile_all
// name: main.(*flowQueue).drop
// address: 0x6d68c0
// body: available
// range: 0x6d68c0-0x6d69cf inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___flowQueue__drop(main_flowQueue *q,int lane,main_packetFlow *flow,string reason)

{
  int *piVar1;
  internal_runtime_maps_Map *m;
  int iVar2;
  int *extraout_RAX;
  void *~r0;
  int *extraout_RAX_00;
  main_flowQueue *extraout_RAX_01;
  main_packetFlow *extraout_RCX;
  int extraout_RBX;
  undefined1 *unaff_RBP;
  undefined1 *puVar3;
  undefined8 in_RSI;
  undefined8 extraout_RSI;
  undefined8 in_RDI;
  undefined8 extraout_RDI;
  int unaff_R14;
  
  do {
                    /* Unresolved local var: string prefix@[???] */
    puVar3 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar3 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(main_flowQueue **)((int)register0x00000020 + 8) = q;
      *(int *)((int)register0x00000020 + 0x10) = lane;
      *(undefined8 *)((int)register0x00000020 + 0x20) = in_RDI;
      *(undefined8 *)((int)register0x00000020 + 0x28) = in_RSI;
      *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d68eb;
      main___flowQueue__pop(q,lane,flow,*(__uint8 *)((int)register0x00000020 + -0x38));
      m = *(internal_runtime_maps_Map **)(*(int *)((int)register0x00000020 + 8) + 0x1e0);
      *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d690d;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,m,
                 *(string *)((int)register0x00000020 + -0x38),
                 *(void **)((int)register0x00000020 + 0x20));
      *extraout_RAX = *extraout_RAX + 1;
      if (*(uint *)((int)register0x00000020 + 0x10) < 3) {
        iVar2 = *(int *)((int)register0x00000020 + 8);
        piVar1 = (int *)(iVar2 + 0x188 + *(uint *)((int)register0x00000020 + 0x10) * 8);
        *piVar1 = *piVar1 + 1;
        *(undefined8 *)((int)register0x00000020 + -0x10) = *(undefined8 *)(iVar2 + 0x1e8);
        *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d6969;
        runtime_concatstring2
                  ((runtime_tmpBuf *)0x0,*(string *)((int)register0x00000020 + -0x38),
                   *(string *)((int)register0x00000020 + -0x28),
                   *(string *)((int)register0x00000020 + -0x18));
        *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d6985;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b890,
                   *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x10),
                   *(string *)((int)register0x00000020 + -0x38),~r0);
        *extraout_RAX_00 = *extraout_RAX_00 + 1;
        return;
      }
      *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d6993;
      runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x38);
      q = extraout_RAX_01;
      flow = extraout_RCX;
      lane = extraout_RBX;
      in_RSI = extraout_RSI;
      in_RDI = extraout_RDI;
    }
    *(main_flowQueue **)((int)register0x00000020 + 8) = q;
    *(int *)((int)register0x00000020 + 0x10) = lane;
    *(main_packetFlow **)((int)register0x00000020 + 0x18) = flow;
    *(undefined8 *)((int)register0x00000020 + 0x20) = in_RDI;
    *(undefined8 *)((int)register0x00000020 + 0x28) = in_RSI;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x6d69b2;
    runtime_morestack_noctxt();
    q = *(main_flowQueue **)((int)register0x00000020 + 8);
    lane = *(int *)((int)register0x00000020 + 0x10);
    flow = *(main_packetFlow **)((int)register0x00000020 + 0x18);
    in_RDI = *(undefined8 *)((int)register0x00000020 + 0x20);
    in_RSI = *(undefined8 *)((int)register0x00000020 + 0x28);
    unaff_RBP = puVar3;
  } while( true );
}

