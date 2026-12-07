// rea decompile_all
// name: main.(*Router).Close
// address: 0x6dc160
// body: available
// range: 0x6dc160-0x6dc2f1 inclusive
// range: 0x6dc30a-0x6dc31d inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__Close(main_Router *r,error ~r0)

{
  undefined8 *extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  time_Timer *in_RBX;
  time_Timer *extraout_RBX;
  time_Timer *extraout_RBX_00;
  void *~r0_00;
  int ~r0_01;
  bool ~r1;
  int unaff_R14;
  uint16 local_68 [4];
  error ~r0_local;
  runtime_scase local_50;
  chan_struct___ local_40;
  code *local_30 [2];
  func__ *local_20;
  main_Router *local_18;
  code **local_10;
  
                    /* Unresolved local var: time.Timer * timer@[???] */
  while (&local_20 <= *(func__ ***)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RBX = extraout_RBX_00;
  }
  local_20 = main___Router__Close_func1;
  local_18 = r;
  if ((r->closeOnce).done.v == 0) {
    sync___Once__doSlow(&r->closeOnce,&local_20);
    in_RBX = extraout_RBX;
  }
  time_NewTimer(2000000000,in_RBX);
  local_30[0] = main___Router__Close_deferwrap1;
  local_10 = local_30;
  local_40 = r->closeDone;
  local_50.c = (runtime_hchan *)*extraout_RAX;
  runtime_selectgo(&local_50,local_68,(uintptr *)0x0,0,2,true,~r0_01,~r1);
  if (extraout_RAX_00 == 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
    extraout_RAX_01[1] = 0x2e;
    *extraout_RAX_01 = &DAT_0076ec10;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    (**local_10)();
    return;
  }
  ~r0_local.tab = (r->closeError).tab;
  ~r0_local.data = (r->closeError).data;
  (**local_10)();
  return;
}

