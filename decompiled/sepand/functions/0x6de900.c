// rea decompile_all
// name: main.(*tunReadBatchChoice).UnmarshalJSON
// address: 0x6de900
// body: available
// range: 0x6de900-0x6dea1d inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___tunReadBatchChoice__UnmarshalJSON
               (main_tunReadBatchChoice *choice,__uint8 data,error ~r0)

{
  error err;
  undefined8 *extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  void *in_RDI;
  void *~r0_00;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  __uint8 in_stack_ffffffffffffffa0;
  interface___ in_stack_ffffffffffffffb8;
  __encoding_json_internal_jsonopts_Options in_stack_ffffffffffffffc8;
  
                    /* Unresolved local var: bool * * &value@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
                    /* Unresolved local var: error err@[???] */
  runtime_mallocgcSmallScanNoHeaderSC1(8,(internal_abi_Type *)&DAT_00a38778,true,in_RDI);
  err.data = &encoding_json_internal_jsonopts_DefaultOptionsV1;
  err.tab = (internal_abi_ITab *)&PTR_DAT_00ad1178;
  encoding_json_v2_Unmarshal
            (in_stack_ffffffffffffffa0,in_stack_ffffffffffffffb8,in_stack_ffffffffffffffc8,err);
  if ((extraout_RAX_00 == 0) && ((undefined1 *)*extraout_RAX != (undefined1 *)0x0)) {
    *choice = *(main_tunReadBatchChoice *)*extraout_RAX;
    return;
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
  extraout_RAX_01[1] = 0x25;
  *extraout_RAX_01 = &DAT_0076a684;
  return;
}

