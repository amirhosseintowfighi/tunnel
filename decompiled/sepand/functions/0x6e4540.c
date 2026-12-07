// rea decompile_all
// name: main.(*tcpCongestionChoice).UnmarshalJSON
// address: 0x6e4540
// body: available
// range: 0x6e4540-0x6e46c4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___tcpCongestionChoice__UnmarshalJSON(main_tcpCongestionChoice *c,__uint8 data,error ~r0)

{
  int iVar1;
  error err;
  undefined8 *extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  int in_RCX;
  main_tcpCongestionChoice *extraout_RCX;
  sdword *in_RBX;
  uint8 *extraout_RSI;
  uint8 *puVar2;
  void *in_RDI;
  void *extraout_RDI;
  void *extraout_RDI_00;
  void *~r0_00;
  undefined8 *extraout_R11;
  int unaff_R14;
  bool bVar3;
  undefined1 uStack0000000000000000;
  __uint8 in_stack_ffffffffffffffa0;
  interface___ in_stack_ffffffffffffffb8;
  __encoding_json_internal_jsonopts_Options in_stack_ffffffffffffffc8;
  
                    /* Unresolved local var: string * &value@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a8a718,true,in_RDI);
  if ((in_RCX == 4) && (*in_RBX == 0x6c6c756e)) {
    bVar3 = true;
    ~r0_00 = extraout_RDI;
  }
  else {
    err.data = &encoding_json_internal_jsonopts_DefaultOptionsV1;
    err.tab = (internal_abi_ITab *)&PTR_DAT_00ad1178;
    encoding_json_v2_Unmarshal
              (in_stack_ffffffffffffffa0,in_stack_ffffffffffffffb8,in_stack_ffffffffffffffc8,err);
    bVar3 = extraout_RAX_00 != 0;
    ~r0_00 = extraout_RDI_00;
  }
  if (!bVar3) {
    iVar1 = extraout_RAX[1];
    puVar2 = (uint8 *)*extraout_RAX;
    if (((iVar1 == 0) || (((iVar1 == 5 && (*(sdword *)puVar2 == 0x69627563)) && (puVar2[4] == 99))))
       || (((iVar1 == 3 && (*(short *)puVar2 == 0x6262)) && (puVar2[2] == 0x72)))) {
      c->len = iVar1;
      if (runtime_writeBarrier._0_4_ != 0) {
        puVar2 = c->str;
        runtime_gcWriteBarrier2();
        *extraout_R11 = extraout_RSI;
        extraout_R11[1] = puVar2;
        c = extraout_RCX;
        puVar2 = extraout_RSI;
      }
      c->str = puVar2;
      return;
    }
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
  extraout_RAX_01[1] = 0x31;
  *extraout_RAX_01 = &DAT_0076ff44;
  return;
}

