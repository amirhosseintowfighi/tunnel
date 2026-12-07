// rea decompile_all
// name: main.strictQueueInteger
// address: 0x6dea20
// body: available
// range: 0x6dea20-0x6dec4c inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_strictQueueInteger(__uint8 data,int minimum,int maximum,string name,int ~r0,error ~r1)

{
  int iVar1;
  __uint8 in;
  __interface___ a;
  __encoding_json_internal_jsonopts_Options opts;
  error err;
  int *extraout_RAX;
  int extraout_RAX_00;
  int extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  void *x;
  void *x_00;
  uint64 in_RSI;
  void *in_RDI;
  void *~r0_00;
  void *in_R8;
  int unaff_R14;
  string in_stack_ffffffffffffff70;
  interface___ *in_stack_ffffffffffffff80;
  interface___ in_stack_ffffffffffffff88;
  error in_stack_ffffffffffffff98;
  int in_stack_ffffffffffffffa8;
  internal_abi_ITab *in_stack_ffffffffffffffb0;
  void *in_stack_ffffffffffffffb8;
  int *local_10;
  
                    /* Unresolved local var: int * * &value@[???] */
  while (&local_10 <= *(int ***)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
                    /* Unresolved local var: error err@[???] */
  runtime_mallocgcSmallScanNoHeaderSC1(8,(internal_abi_Type *)&DAT_00a44e18,true,in_RDI);
  in.cap = (int)in_stack_ffffffffffffff80;
  in.array = in_stack_ffffffffffffff70.str;
  in.len = in_stack_ffffffffffffff70.len;
  opts.cap = in_stack_ffffffffffffffa8;
  opts.array = (encoding_json_internal_jsonopts_Options *)in_stack_ffffffffffffff98.tab;
  opts.len = (int)in_stack_ffffffffffffff98.data;
  err.data = in_stack_ffffffffffffffb8;
  err.tab = in_stack_ffffffffffffffb0;
  local_10 = extraout_RAX;
  encoding_json_v2_Unmarshal(in,in_stack_ffffffffffffff88,opts,err);
  if ((((extraout_RAX_00 == 0) && ((int *)*local_10 != (int *)0x0)) &&
      (iVar1 = *(int *)*local_10, (int)in_RDI <= iVar1)) && (iVar1 <= (int)in_RSI)) {
    return;
  }
  runtime_convTstring(in_stack_ffffffffffffff70,in_R8);
  runtime_convT64((uint64)in_RDI,x);
  runtime_convT64(in_RSI,x_00);
  a.len = (int)in_stack_ffffffffffffff88._type;
  a.cap = (int)in_stack_ffffffffffffff88.data;
  a.array = in_stack_ffffffffffffff80;
  fmt_errorf(in_stack_ffffffffffffff70,a,in_stack_ffffffffffffff98);
  if (extraout_RAX_01 == 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
    extraout_RAX_02[1] = 0x1c;
    *extraout_RAX_02 = &DAT_00764edc;
  }
  return;
}

