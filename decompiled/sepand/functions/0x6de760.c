// rea decompile_all
// name: main.Endpoint.String
// address: 0x6de760
// body: available
// range: 0x6de760-0x6de858 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: ~r0.len */

void main_Endpoint_String(main_Endpoint e,string ~r0)

{
  string ~r0_00;
  string a0;
  string a0_00;
  string a1;
  string a1_00;
  string ~r0_01;
  uint8 *in_RAX;
  int64 in_RCX;
  int in_RBX;
  int extraout_RBX;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  uint8 *in_stack_ffffffffffffff90;
  int in_stack_ffffffffffffff98;
  undefined1 uVar1;
  undefined7 in_stack_ffffffffffffffa1;
  int in_stack_ffffffffffffffa8;
  string in_stack_ffffffffffffffb0;
  string in_stack_ffffffffffffffc0;
  uint8 *puStack_30;
  int ~r0_len;
  uint8 *~r0_ptr;
  
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  ~r0_00.len = in_stack_ffffffffffffff98;
  ~r0_00.str = in_stack_ffffffffffffff90;
  internal_strconv_FormatInt(in_RCX,10,~r0_00);
  uVar1 = 0x3a;
  internal_bytealg_IndexByteString();
  if (in_stack_ffffffffffffffa8 < 0) {
    a0_00.len = in_RBX;
    a0_00.str = in_RAX;
    a1_00.str._1_7_ = in_stack_ffffffffffffffa1;
    a1_00.str._0_1_ = uVar1;
    a1_00.len = in_stack_ffffffffffffffa8;
    runtime_concatstring3
              ((runtime_tmpBuf *)0x0,a0_00,a1_00,in_stack_ffffffffffffffb0,in_stack_ffffffffffffffc0
              );
  }
  else {
    a0.len = in_RBX;
    a0.str = in_RAX;
    a1.str._1_7_ = in_stack_ffffffffffffffa1;
    a1.str._0_1_ = uVar1;
    a1.len = in_stack_ffffffffffffffa8;
    ~r0_01.len = extraout_RBX;
    ~r0_01.str = puStack_30;
    runtime_concatstring4
              ((runtime_tmpBuf *)0x0,a0,a1,in_stack_ffffffffffffffb0,in_stack_ffffffffffffffc0,
               ~r0_01);
  }
  return;
}

